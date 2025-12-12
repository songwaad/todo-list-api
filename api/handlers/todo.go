package handlers

import (
	"todo-api/api/presenters"
	"todo-api/entities"
	"todo-api/usecases/todo"

	"github.com/gofiber/fiber/v2"
)

func AddTodo(service todo.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		input := new(entities.Todo)
		if err := c.BodyParser(input); err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		createdTodo, err := service.CreateTodo(input)
		if err != nil {
			c.Status(fiber.StatusInternalServerError)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		return c.JSON(presenters.TodoSuccessResponse(createdTodo))
	}
}

func GetTodoByID(service todo.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		todoID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		todoItem, err := service.GetTodoByID(uint(todoID))
		if err != nil {
			c.Status(fiber.StatusNotFound)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		return c.JSON(presenters.TodoSuccessResponse(todoItem))
	}
}

func GetTodosByUserID(service todo.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Params("user_id")

		todos, err := service.GetTodosByUserID(userID)
		if err != nil {
			c.Status(fiber.StatusNotFound)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		return c.JSON(presenters.TodosSuccessResponse(todos))
	}
}

func UpdateTodo(service todo.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		todoID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		input := new(entities.Todo)
		if err := c.BodyParser(input); err != nil {
			return err
		}

		updatedTodo, err := service.UpdateTodo(uint(todoID), input)
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		return c.JSON(presenters.TodoSuccessResponse(updatedTodo))
	}
}

func DeleteTodo(service todo.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		todoID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		if err := service.DeleteTodo(uint(todoID)); err != nil {
			c.Status(fiber.StatusInternalServerError)
			return c.JSON(presenters.TodoErrorResponse(err))
		}

		return c.JSON(&fiber.Map{
			"status": true,
			"data": &fiber.Map{
				"message": "Todo deleted successfully",
			},
			"error": nil,
		})
	}
}
