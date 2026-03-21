package gin

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	appverification "github.com/psavelis/digital-eca/internal/application/verification"
	"github.com/psavelis/digital-eca/internal/infrastructure/http/gin/middleware"
)

const maxDocumentSizeBytes = 5 * 1024 * 1024 // 5 MB

var allowedMIMETypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
}

type verifyHandler struct {
	uc AgeVerifier
}

func newVerifyHandler(uc AgeVerifier) *verifyHandler {
	return &verifyHandler{uc: uc}
}

func (h *verifyHandler) handle(c *gin.Context) {
	if err := c.Request.ParseMultipartForm(maxDocumentSizeBytes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body too large or malformed"})
		return
	}

	sessionID := strings.TrimSpace(c.PostForm("session_id"))
	userID := strings.TrimSpace(c.PostForm("user_id"))
	cpf := strings.TrimSpace(c.PostForm("cpf"))

	if sessionID == "" || userID == "" || cpf == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id, user_id, and cpf are required"})
		return
	}

	fileHeader, err := c.FormFile("id_document")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_document field is required"})
		return
	}
	if fileHeader.Size > maxDocumentSizeBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "id_document exceeds the 5 MB size limit"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer file.Close()

	// Read into memory only; never written to disk or persistent store (LGPD Art. 46).
	docBytes, err := io.ReadAll(io.LimitReader(file, maxDocumentSizeBytes))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read uploaded file"})
		return
	}

	// Validate MIME type from content (not trusted header/extension).
	detectedMIME := http.DetectContentType(docBytes)
	if !allowedMIMETypes[detectedMIME] {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "id_document must be a JPEG or PNG image"})
		return
	}

	cmd := appverification.VerifyAgeCommand{
		RequestID:         middleware.GetRequestID(c),
		UserID:            userID,
		CPF:               cpf,
		LivenessSessionID: sessionID,
		DocumentImage:     docBytes,
	}

	resp, err := h.uc.Execute(c.Request.Context(), cmd)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "verification pipeline error"})
		return
	}

	status := http.StatusOK
	if !resp.Passed {
		status = http.StatusForbidden
	}
	c.JSON(status, resp)
}
