package main

import (
	"log"

	"learn-gin/config"
	"learn-gin/model"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	if err := config.ConnectDB(cfg); err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := config.DB.AutoMigrate(&model.Todo{}); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	r := gin.Default()
	SetupRoutes(r)

	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
