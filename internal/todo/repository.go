package todo

import "errors"

var ErrNotFound = errors.New("todo not found")

type Repository interface {
	Create(todo *Todo) error
	List() ([]Todo, error)
	GetByID(id uint) (*Todo, error)
	Update(todo *Todo) error
	Delete(id uint) error
}
