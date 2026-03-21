// Package gin wires all HTTP routes and middleware for the Digital ECA API.
package gin

import (
	"context"
	"embed"
	"net/http"

	"github.com/gin-gonic/gin"

	appverification "github.com/psavelis/digital-eca/internal/application/verification"
	"github.com/psavelis/digital-eca/internal/infrastructure/http/gin/middleware"
)

// AgeVerifier is the interface the HTTP transport requires from the application layer.
// Defined at the consumer (transport layer) following Go interface conventions.
type AgeVerifier interface {
	InitSession(ctx context.Context, cmd appverification.InitSessionCommand) (appverification.InitSessionResponse, error)
	Execute(ctx context.Context, cmd appverification.VerifyAgeCommand) (appverification.VerifyAgeResponse, error)
}

// NewRouter constructs and returns a configured *gin.Engine.
func NewRouter(uc AgeVerifier, webFS embed.FS, rps float64, burst int) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RateLimit(rps, burst))

	r.GET("/", func(c *gin.Context) {
		data, err := webFS.ReadFile("web/index.html")
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/v1/verify")
	{
		sh := newSessionHandler(uc)
		v1.POST("/session", sh.handle)

		vh := newVerifyHandler(uc)
		v1.POST("/document", vh.handle)
	}

	return r
}
