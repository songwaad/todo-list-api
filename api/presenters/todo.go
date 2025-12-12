package presenters

import (
	"todo-api/entities"

	"github.com/gofiber/fiber/v2"
)

func TodoSuccessResponse(data *entities.Todo) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func TodosSuccessResponse(data []entities.Todo) *fiber.Map {
	return &fiber.Map{
		"status": true,
		"data":   data,
		"error":  nil,
	}
}

func TodoErrorResponse(err error) *fiber.Map {
	return &fiber.Map{
		"status": false,
		"data":   nil,
		"error":  err.Error(),
	}
}
