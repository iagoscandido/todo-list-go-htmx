package services

import (
	"errors"
	"learning-go-htmx/models"
	"learning-go-htmx/repository"
)

func CreateTodo(title string) (models.Todo, error) {

	if title == "" {
		return models.Todo{}, errors.New("title cannot be empty")
	}

	todo := models.Todo{
		Title:     title,
		Completed: false,
	}

	return repository.Create(todo)
}
