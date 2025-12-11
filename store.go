package main

import (
	"context"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type TodoStore struct {
	db *gorm.DB
}

func NewTodoStore() (*TodoStore, error) {
	dsn := "user=user password=motdepasse host=localhost port=5432 dbname=ma_base sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), nil)

	if err != nil {
		return nil, err
	}

	db.AutoMigrate(Todo{})

	return &TodoStore{
		db: db,
	}, nil
}

func (s *TodoStore) Close() error {
	db, err := s.db.DB()
	if err != nil {
		return err
	}
	return db.Close()
}

func (s *TodoStore) Create(ctx context.Context, todoInput TodoInput) (*Todo, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	todo := &Todo{
		Title: todoInput.Title,
		Done:  todoInput.Done,
	}

	result := s.db.WithContext(ctx).Create(todo)
	if result.Error != nil {
		return nil, result.Error
	}
	return todo, nil
}

func (s *TodoStore) Delete(ctx context.Context, todoId int) bool {
	if ctx.Err() != nil {
		return false
	}

	result := s.db.WithContext(ctx).Delete(Todo{}, todoId)

	if result.Error != nil {
		return false
	}

	return result.RowsAffected > 0
}

func (s *TodoStore) Get(ctx context.Context, todoId int) (*Todo, bool) {
	if ctx.Err() != nil {
		return nil, false
	}

	var todo *Todo
	result := s.db.WithContext(ctx).First(&todo, todoId)
	if result.Error != nil {
		return nil, false
	}

	return todo, true
}

func (s *TodoStore) List(ctx context.Context) []*Todo {
	if ctx.Err() != nil {
		return nil
	}

	var todos []*Todo
	result := s.db.WithContext(ctx).Find(&todos)
	if result.Error != nil {
		return nil
	}

	return todos

}
