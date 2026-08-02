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
