package repository

import (
	"errors"

	"learn-gin/internal/todo"

	"gorm.io/gorm"
)

type TodoModel struct {
	gorm.Model
	Task        string `gorm:"size:120;not null"`
	Description string `gorm:"size:1000"`
	Done        bool   `gorm:"not null;default:false"`
}

func (TodoModel) TableName() string {
	return "todos"
}

type todoGORMRepository struct {
	db *gorm.DB
}

func NewTodoGORMRepository(db *gorm.DB) todo.Repository {
	return &todoGORMRepository{db: db}
}

func MigrateTodo(db *gorm.DB) error {
	return db.AutoMigrate(&TodoModel{})
}

func (r *todoGORMRepository) Create(entity *todo.Todo) error {
	model := todoModelFromEntity(entity)
	if err := r.db.Create(&model).Error; err != nil {
		return err
	}

	entity.ID = model.ID
	entity.CreatedAt = model.CreatedAt
	entity.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *todoGORMRepository) List() ([]todo.Todo, error) {
	var models []TodoModel
	if err := r.db.Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}

	todos := make([]todo.Todo, 0, len(models))
	for _, model := range models {
		todos = append(todos, todoEntityFromModel(model))
	}
	return todos, nil
}

func (r *todoGORMRepository) GetByID(id uint) (*todo.Todo, error) {
	var model TodoModel
	if err := r.db.First(&model, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, todo.ErrNotFound
	} else if err != nil {
		return nil, err
	}

	entity := todoEntityFromModel(model)
	return &entity, nil
}

func (r *todoGORMRepository) Update(entity *todo.Todo) error {
	if err := r.db.Model(&TodoModel{}).
		Where("id = ?", entity.ID).
		Updates(map[string]any{
			"task":        entity.Task,
			"description": entity.Description,
			"done":        entity.Done,
		}).Error; err != nil {
		return err
	}

	var model TodoModel
	if err := r.db.First(&model, entity.ID).Error; err != nil {
		return err
	}
	entity.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *todoGORMRepository) Delete(id uint) error {
	result := r.db.Delete(&TodoModel{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return todo.ErrNotFound
	}
	return nil
}

func todoModelFromEntity(entity *todo.Todo) TodoModel {
	model := TodoModel{
		Task:        entity.Task,
		Description: entity.Description,
		Done:        entity.Done,
	}
	model.ID = entity.ID
	return model
}

func todoEntityFromModel(model TodoModel) todo.Todo {
	return todo.Todo{
		ID:          model.ID,
		Task:        model.Task,
		Description: model.Description,
		Done:        model.Done,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
	}
}
