# Go Instructions

1. Initialize go module

   ```bash
       go mod init <dir>
   ```

2. Install dependacies if needed

   ```bash
       go get <dependancy>
   ```

3. Run

   ```bash
       go run main.go
   ```

## Technologies

- Go
- Gin
- HTMX
- Tailwindcss

## Project Structure

```md
.
├── controllers
│ └── todoController.go
├── db
│ └── db.go
├── go.mod
├── go.sum
├── main.go
├── models
│ └── todo.go
├── README.md
├── repository
│ └── todoRepository.go
├── services
│ └── todoService.go
├── static
│ └── js
│ └── htmx.min.js
├── templates
│ ├── form.html
│ ├── index.html
│ ├── todo-edit.html
│ └── todo-item.html
├── todos.db
└── views

10 directories, 15 files
```
