package routes

import (
	"todo-api/api/handlers"
	"todo-api/infra"
	"todo-api/usecases/category"

	"github.com/gofiber/fiber/v2"
)

func CategoryRoutes(app fiber.Router, service category.Service) {
	app.Post("/categories", infra.Protected(), handlers.AddCategory(service))
	app.Get("/categories/:id", infra.Protected(), handlers.GetCategoryByID(service))
	app.Get("/categories/user/:user_id", infra.Protected(), handlers.GetCategoriesByUserID(service))
	app.Put("/categories/:id", infra.Protected(), handlers.UpdateCategory(service))
	app.Delete("/categories/:id", infra.Protected(), handlers.DeleteCategory(service))
}
