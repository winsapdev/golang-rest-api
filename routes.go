package main

import (
	"learn-gin/controller"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/todo", controller.AllTodo)
}
