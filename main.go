package main

import (
	"learn-gin/config"
	"learn-gin/model"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	config.ConnectDB()
	config.DB.AutoMigrate(&model.Todo{})

	SetupRoutes(r)

	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
