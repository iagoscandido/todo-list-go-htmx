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

func FindAll(todo models.Todo) ([]models.Todo, error) {
	rows, err := db.DB.Query("SELECT id, title, completed FROM todos")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	todos := []models.Todo{}

	for rows.Next() {
		todo := models.Todo{}
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed)

		if err != nil {
			return nil, err
		}

		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}
