package http

import (
	"learn-gin/internal/http/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, todoHandler *handler.TodoHandler) {
	todos := r.Group("/todo")
	todos.GET("", todoHandler.List)
	todos.GET("/:id", todoHandler.GetByID)
	todos.POST("", todoHandler.Create)
	todos.PUT("/:id", todoHandler.Update)
	todos.DELETE("/:id", todoHandler.Delete)
}
