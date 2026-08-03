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

func FindAllTodos() ([]models.Todo, error) {
	todos, err := repository.FindAll(models.Todo{})

	if err != nil {
		return nil, errors.New("No todos found")
	}

	return todos, nil
}
