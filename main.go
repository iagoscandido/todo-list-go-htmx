package main

import (
	"learning-go-htmx/db"
	"net/http"

	"learning-go-htmx/models"

	"github.com/gin-gonic/gin"
)

var Todo = models.Todo{}
var Todos []models.Todo

func homeHandler(c *gin.Context) {
	rows, err := db.DB.Query("SELECT id, title, completed FROM todos")
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	for rows.Next() {

		rows.Scan(&Todo.ID, &Todo.Title, &Todo.Completed)
		Todos = append(Todos, Todo)
	}

	if err := rows.Err(); err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.HTML(http.StatusOK, "index.html", gin.H{
		"Todos": Todos,
	})
}

func addTodoHandler(c *gin.Context) {
	title := c.PostForm("title")
	addTodoQuery, err := db.DB.Exec("INSERT INTO todos (title, completed) VALUES (?, ?)", title, false)

	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	id, _ := addTodoQuery.LastInsertId()
	newTodo := models.Todo{
		ID:        int(id),
		Title:     title,
		Completed: false,
	}

	c.HTML(http.StatusOK, "todo-item", newTodo)

}

func main() {
	db.InitDB()
	defer db.DB.Close()

	r := gin.Default()
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	r.GET("/", homeHandler)
	r.POST("/todos", addTodoHandler)

	r.Run(":8080")
}
