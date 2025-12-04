package handlers

import (
	"net/http"
	"todo-api/api/presenters"
	"todo-api/usecases/user"

	"github.com/gofiber/fiber/v2"
)

func AddUser(service user.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		input := make(map[string]string)
		if err := c.BodyParser(&input); err != nil {
			c.Status(http.StatusBadRequest)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		username := input["username"]
		password := input["password"]

		createdUser, err := service.Register(username, password)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		return c.JSON(presenters.UserSuccessResponse(createdUser))
	}
}

func GetAllUsers(service user.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		users, err := service.GetAllUsers()
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		return c.JSON(presenters.UsersSuccessResponse(users))
	}
}

func GetUserByID(service user.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		user, err := service.GetUserByID(id)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		return c.JSON(presenters.UserSuccessResponse(user))
	}
}

func GetUserByUsername(service user.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		username := c.Params("username")
		user, err := service.GetUserByUsername(username)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		return c.JSON(presenters.UserSuccessResponse(user))
	}
}

func DeleteUser(service user.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")

		err := service.DeleteUser(id)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		return c.JSON(&fiber.Map{
			"status": true,
			"data":   "User deleted successfully",
			"error":  nil,
		})
	}
}
