package controller

import (
	"log"
	"net/http"
	"strings"

	"learn-gin/config"
	"learn-gin/model"

	"github.com/gin-gonic/gin"
)

func CreateTodo(c *gin.Context) {
	var req model.CreateTodoReq

	// validasi request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// trim req.task
	req.Task = strings.TrimSpace(req.Task)
	if req.Task == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "task must not be blank"})
		return
	}

	todo := model.Todo{
		Task:        req.Task,
		Description: strings.TrimSpace(req.Description),
		Done:        req.Done,
	}

	if err := config.DB.Create(&todo).Error; err != nil {
		log.Printf("create todo: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create todo"})
		return
	}
	c.JSON(http.StatusCreated, todo)
}

func AllTodo(c *gin.Context) {
	var todos []model.Todo

	if err := config.DB.Find(&todos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to retreieve todos"})
		return
	}

	response := make([]model.ListTodoRes, 0, len(todos))
	for _, todo := range todos {
		response = append(response, model.ListTodoRes{
			Task:        todo.Task,
			Description: todo.Description,
			Done:        todo.Done,
			CreatedAt:   todo.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

func GetTodoByID(c *gin.Context) {
	var todo model.Todo
	param := c.Param("id")
	if err := config.DB.First(&todo, param).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "not found",
		})
		return
	}
	c.JSON(http.StatusOK, model.TodoRes{
		Task:        todo.Task,
		Description: todo.Description,
		Done:        todo.Done,
		CreatedAt:   todo.CreatedAt,
	})
}

func UpdateTodo(c *gin.Context) {
	var req model.UpdateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.Task = strings.TrimSpace(req.Task)
	if req.Task == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "task must not be blank"})
		return
	}

	var todo model.Todo
	if err := config.DB.First(&todo, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}

	if err := config.DB.Model(&todo).
		Select("Task", "Description", "Done").
		Updates(model.Todo{
			Task:        req.Task,
			Description: strings.TrimSpace(req.Description),
			Done:        req.Done,
		}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update todo"})
		return
	}

	c.JSON(http.StatusOK, model.TodoRes{
		CreatedAt:   todo.CreatedAt,
		Task:        req.Task,
		Description: strings.TrimSpace(req.Description),
		Done:        req.Done,
	})
}

func DeleteTodo(c *gin.Context) {
	var todo model.Todo
	id := c.Param("id")
	if err := config.DB.First(&todo, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "not found",
		})
		return
	}
	config.DB.Delete(&todo, id)
	c.JSON(http.StatusOK, gin.H{"message": "todo deleted"})
}
