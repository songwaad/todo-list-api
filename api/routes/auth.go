package routes

import (
	"todo-api/api/handlers"
	"todo-api/infra"
	"todo-api/usecases/auth"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app fiber.Router, service auth.Service) {
	app.Post("/login", handlers.Login(service))
	app.Post("/logout", handlers.Logout())

	app.Get("/user", infra.Protected(), handlers.GetUser())
}
