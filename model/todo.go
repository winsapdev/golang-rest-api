package model

import (
	"time"

	"gorm.io/gorm"
)

// main table
type Todo struct {
	gorm.Model         // this will create id, created_at, updated_at
	Task        string `json:"task"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

type CreateTodoReq struct {
	Task        string `json:"task" binding:"required,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Done        bool   `json:"done"`
}

type UpdateTodoReq struct {
	Task        string `json:"task" binding:"required,max=120"`
	Description string `json:"description" binding:"max=1000"`
	Done        bool   `json:"done"`
}

// list all todo response
type ListTodoRes struct {
	Task        string    `json:"task"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
}

// single todo response
type TodoRes struct {
	Task        string    `json:"task"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
}
