package router

import (
	"AI/handler"

	"github.com/gin-gonic/gin"
)

func BasicRouter(r *gin.Engine) {
	api := r.Group("/api")
	api.POST("/char_AI", handler.AIChatHandler())

}
