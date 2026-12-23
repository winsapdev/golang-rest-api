package model

import "gorm.io/gorm"

type Todo struct {
	gorm.Model         // this will create id, created_at, updated_at
	Task        string `json:"task"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}
