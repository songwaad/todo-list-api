package routes

import (
	"todo-api/api/handlers"
	"todo-api/infra"
	"todo-api/usecases/todo"

	"github.com/gofiber/fiber/v2"
)

func TodoRoutes(app fiber.Router, service todo.Service) {
	app.Post("/todos", infra.Protected(), handlers.AddTodo(service))
	app.Get("/todos/:id", infra.Protected(), handlers.GetTodoByID(service))
	app.Get("/todos/user/:user_id", infra.Protected(), handlers.GetTodosByUserID(service))
	app.Put("/todos/:id", infra.Protected(), handlers.UpdateTodo(service))
	app.Delete("/todos/:id", infra.Protected(), handlers.DeleteTodo(service))
}
