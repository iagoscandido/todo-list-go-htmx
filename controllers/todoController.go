package controllers

import (
	"learning-go-htmx/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateTodoController(c *gin.Context) {
	title := c.PostForm("title")

	todo, err := services.CreateTodo(title)

	if err != nil {
		c.String(http.StatusBadRequest, err.Error())
		return
	}

	c.HTML(http.StatusCreated, "todo-item", todo)
}

func FindAllTodosController(c *gin.Context) {
	todos, err := services.FindAllTodos()

	if err != nil {
		c.String(http.StatusNotFound, err.Error())
		return
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Todos": todos,
	})
}
