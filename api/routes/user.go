package routes

import (
	"todo-api/api/handlers"
	"todo-api/infra"
	"todo-api/usecases/user"

	"github.com/gofiber/fiber/v2"
)

func UserRoutes(app fiber.Router, service user.Service) {
	app.Post("/users", handlers.AddUser(service))

	app.Get("/users", infra.Protected(), handlers.GetAllUsers(service))
	app.Get("/users/:id", infra.Protected(), handlers.GetUserByID(service))
	app.Get("/users/username/:username", infra.Protected(), handlers.GetUserByUsername(service))
	app.Delete("/users/:id", infra.Protected(), handlers.DeleteUser(service))
}
