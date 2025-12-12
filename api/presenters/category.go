package presenters

import (
	"todo-api/entities"

	"github.com/gofiber/fiber/v2"
)

func CategorySuccessResponse(data *entities.Category) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func CategoriesSuccessResponse(data []entities.Category) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func CategoryErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   nil,
		"error":  err.Error(),
	}
}
