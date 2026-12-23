package main

import (
	"log"

	appconfig "learn-gin/internal/config"
	apphttp "learn-gin/internal/http"
	"learn-gin/internal/http/handler"
	todorepository "learn-gin/internal/repository"
	"learn-gin/internal/todo"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := appconfig.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	if err := appconfig.ConnectDB(cfg); err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := todorepository.MigrateTodo(appconfig.DB); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	todoRepository := todorepository.NewTodoGORMRepository(appconfig.DB)
	todoService := todo.NewService(todoRepository)
	todoHandler := handler.NewTodoHandler(todoService)

	router := gin.Default()
	apphttp.RegisterRoutes(router, todoHandler)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
