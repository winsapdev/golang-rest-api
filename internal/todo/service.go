package todo

import (
	"errors"
	"strings"
)

type Service interface {
	Create(input CreateInput) (*Todo, error)
	List() ([]Todo, error)
	GetByID(id uint) (*Todo, error)
	Update(id uint, input UpdateInput) (*Todo, error)
	Delete(id uint) error
}

type service struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &service{repository: repository}
}

func (s *service) Create(input CreateInput) (*Todo, error) {
	task := strings.TrimSpace(input.Task)
	if task == "" {
		return nil, errors.New("task must not be blank")
	}

	entity := &Todo{
		Task:        task,
		Description: strings.TrimSpace(input.Description),
		Done:        input.Done,
	}
	if err := s.repository.Create(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

func (s *service) List() ([]Todo, error) {
	return s.repository.List()
}

func (s *service) GetByID(id uint) (*Todo, error) {
	return s.repository.GetByID(id)
}

func (s *service) Update(id uint, input UpdateInput) (*Todo, error) {
	task := strings.TrimSpace(input.Task)
	if task == "" {
		return nil, errors.New("task must not be blank")
	}

	entity, err := s.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	entity.Task = task
	entity.Description = strings.TrimSpace(input.Description)
	entity.Done = input.Done

	if err := s.repository.Update(entity); err != nil {
		return nil, err
	}
	return entity, nil
}

func (s *service) Delete(id uint) error {
	if _, err := s.repository.GetByID(id); err != nil {
		return err
	}
	return s.repository.Delete(id)
}
