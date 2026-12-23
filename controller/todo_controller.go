package controller

import (
	"net/http"

	"learn-gin/config"
	"learn-gin/model"

	"github.com/gin-gonic/gin"
)

func CreateTodo(c *gin.Context) {
	var todo model.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	config.DB.Create(&todo)
	c.JSON(http.StatusCreated, todo)
}

func AllTodo(c *gin.Context) {
	var todos []model.Todo

	config.DB.Find(&todos)
	c.JSON(http.StatusOK, todos)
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
	c.JSON(http.StatusOK, todo)
}

func UpdateTodo(c *gin.Context) {
	var todo model.Todo
	param := c.Param("id")
	if err := config.DB.First(&todo, param).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "not found",
		})
		return
	}
	c.ShouldBindJSON(&todo)
	config.DB.Save(&todo)
	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
	var todo model.Todo
	param := c.Param("id")
	if err := config.DB.First(&todo, param).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "not found",
		})
		return
	}
	config.DB.Delete(&todo)
	c.JSON(http.StatusOK, gin.H{"message": "todo deleted"})
}
