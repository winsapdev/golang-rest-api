package handler

import (
	"errors"
	"net/http"
	"strconv"

	"learn-gin/internal/todo"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	service todo.Service
}

type CreateTodoRequest struct {
	Task        string `json:"task" binding:"required,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Done        bool   `json:"done"`
}

type UpdateTodoRequest struct {
	Task        string `json:"task" binding:"required,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Done        bool   `json:"done"`
}

type TodoResponse struct {
	ID          uint   `json:"id"`
	Task        string `json:"task"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func NewTodoHandler(service todo.Service) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) Create(c *gin.Context) {
	var request CreateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Create(todo.CreateInput{
		Task:        request.Task,
		Description: request.Description,
		Done:        request.Done,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, newTodoResponse(result))
}

func (h *TodoHandler) List(c *gin.Context) {
	todos, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve todos"})
		return
	}

	response := make([]TodoResponse, 0, len(todos))
	for i := range todos {
		response = append(response, newTodoResponse(&todos[i]))
	}
	c.JSON(http.StatusOK, response)
}

func (h *TodoHandler) GetByID(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid todo id"})
		return
	}

	result, err := h.service.GetByID(id)
	if errors.Is(err, todo.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve todo"})
		return
	}
	c.JSON(http.StatusOK, newTodoResponse(result))
}

func (h *TodoHandler) Update(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid todo id"})
		return
	}

	var request UpdateTodoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := h.service.Update(id, todo.UpdateInput{
		Task:        request.Task,
		Description: request.Description,
		Done:        request.Done,
	})
	if errors.Is(err, todo.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, newTodoResponse(result))
}

func (h *TodoHandler) Delete(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid todo id"})
		return
	}

	err = h.service.Delete(id)
	if errors.Is(err, todo.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete todo"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "todo deleted"})
}

func parseID(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid todo id")
	}
	return uint(id), nil
}

func newTodoResponse(entity *todo.Todo) TodoResponse {
	return TodoResponse{
		ID:          entity.ID,
		Task:        entity.Task,
		Description: entity.Description,
		Done:        entity.Done,
		CreatedAt:   entity.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   entity.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
