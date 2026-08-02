package repository

import (
	"learning-go-htmx/db"
	"learning-go-htmx/models"
)

func Create(todo models.Todo) (models.Todo, error) {
	result, err := db.DB.Exec("INSERT INTO todos (title) VALUES (?)", todo.Title)

	if err != nil {
		return models.Todo{}, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return models.Todo{}, err
	}

	todo.ID = int(id)

	return todo, nil
}
