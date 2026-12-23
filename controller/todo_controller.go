package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTodo() {
}

func AllTodo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"halo": "world"})
	return
}

func GetTodoByID() {
}

func UpdateTodo() {
}

func DeleteTodo() {
}
