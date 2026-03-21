package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appverification "github.com/psavelis/digital-eca/internal/application/verification"
)

type sessionHandler struct {
	uc AgeVerifier
}

func newSessionHandler(uc AgeVerifier) *sessionHandler {
	return &sessionHandler{uc: uc}
}

func (h *sessionHandler) handle(c *gin.Context) {
	resp, err := h.uc.InitSession(c.Request.Context(), appverification.InitSessionCommand{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create liveness session"})
		return
	}
	c.JSON(http.StatusCreated, resp)
}
