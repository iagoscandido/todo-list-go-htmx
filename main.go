package main

import (
	"learning-go-htmx/controllers"
	"learning-go-htmx/db"
	"net/http"
	"strconv"

	"learning-go-htmx/models"

	"github.com/gin-gonic/gin"
)

func cancelEditTodo(c *gin.Context) {
	id := c.Param("id")

	var todo models.Todo

	err := db.DB.QueryRow("SELECT id, title, completed FROM todos WHERE id=?", id).Scan(&todo.ID, &todo.Title, &todo.Completed)
	if err != nil {
		c.String(http.StatusNotFound, "")
		return
	}

	c.HTML(http.StatusOK, "todo-item", todo)
}

func editTodoHandler(c *gin.Context) {
	id := c.Param("id")

	var todo models.Todo
	err := db.DB.QueryRow(
		"SELECT id, title, completed FROM todos WHERE id=?",
		id,
	).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
	)

	if err != nil {
		c.String(http.StatusNotFound, "Todo não encontrada")
		return
	}

	c.HTML(http.StatusOK, "todo-edit", todo)
}

func updateTodoHandler(c *gin.Context) {
	idStr := c.Param("id")
	title := c.PostForm("title")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid ID")
		return
	}

	_, err = db.DB.Exec("UPDATE todos SET title=? WHERE id=?", title, id)

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	todo := models.Todo{
		ID:    id,
		Title: title,
	}

	c.HTML(http.StatusOK, "todo-item", todo)
}

func deleteTodoHandler(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid ID")
		return
	}

	_, err = db.DB.Exec("DELETE FROM todos WHERE id=?", id)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
	}

}

func main() {
	db.InitDB()
	defer db.DB.Close()

	r := gin.Default()
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	r.GET("/", controllers.FindAllTodosController)
	r.POST("/todos", controllers.CreateTodoController)
	r.GET("/todos/:id/edit", editTodoHandler)
	r.PUT("/todos/:id", updateTodoHandler)
	r.GET("/todos/:id", cancelEditTodo)
	r.DELETE("/todos/:id", deleteTodoHandler)

	r.Run(":8080")
}
