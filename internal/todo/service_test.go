package todo

import (
	"errors"
	"testing"
)

type stubRepository struct {
	created *Todo
	todos   map[uint]*Todo
}

func (r *stubRepository) Create(entity *Todo) error {
	entity.ID = 1
	r.created = entity
	r.todos[entity.ID] = entity
	return nil
}

func (r *stubRepository) List() ([]Todo, error) {
	todos := make([]Todo, 0, len(r.todos))
	for _, entity := range r.todos {
		todos = append(todos, *entity)
	}
	return todos, nil
}

func (r *stubRepository) GetByID(id uint) (*Todo, error) {
	entity, exists := r.todos[id]
	if !exists {
		return nil, ErrNotFound
	}
	return entity, nil
}

func (r *stubRepository) Update(entity *Todo) error {
	r.todos[entity.ID] = entity
	return nil
}

func (r *stubRepository) Delete(id uint) error {
	delete(r.todos, id)
	return nil
}

func TestCreateTrimsTask(t *testing.T) {
	repository := &stubRepository{todos: make(map[uint]*Todo)}
	service := NewService(repository)

	created, err := service.Create(CreateInput{
		Task:        "  Belajar Gin  ",
		Description: "  REST API  ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Task != "Belajar Gin" {
		t.Fatalf("Task = %q, want %q", created.Task, "Belajar Gin")
	}
	if created.Description != "REST API" {
		t.Fatalf("Description = %q, want %q", created.Description, "REST API")
	}
}

func TestCreateRejectsBlankTask(t *testing.T) {
	repository := &stubRepository{todos: make(map[uint]*Todo)}
	service := NewService(repository)

	_, err := service.Create(CreateInput{Task: "   "})
	if err == nil || err.Error() != "task must not be blank" {
		t.Fatalf("Create() error = %v, want task validation error", err)
	}
}

func TestUpdateReturnsNotFound(t *testing.T) {
	repository := &stubRepository{todos: make(map[uint]*Todo)}
	service := NewService(repository)

	_, err := service.Update(99, UpdateInput{Task: "Updated"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update() error = %v, want ErrNotFound", err)
	}
}
