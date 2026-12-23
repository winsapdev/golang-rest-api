package main

import (
	"learn-gin/controller"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/todo", controller.AllTodo)
	r.GET("/todo/:id", controller.GetTodoByID)
	r.POST("/todo", controller.CreateTodo)
	r.DELETE("/todo", controller.DeleteTodo)
	r.PUT("/todo", controller.UpdateTodo)
}
