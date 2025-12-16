package app

import (
	"article-service/internal/posts"

	"github.com/gin-gonic/gin"
)

type HTTPServer struct {
	Engine *gin.Engine
}

func NewHTTPServer(ginMode string, postsHandler *posts.Handler) *HTTPServer {
	// Set Gin mode
	switch ginMode {
	case "release":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	postsHandler.Register(r)
	return &HTTPServer{Engine: r}
}
