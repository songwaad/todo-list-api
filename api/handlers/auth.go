package handlers

import (
	"time"
	"todo-api/api/presenters"
	"todo-api/usecases/auth"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func Login(service auth.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		input := make(map[string]string)
		if err := c.BodyParser(&input); err != nil {
			return err
		}

		username := input["username"]
		password := input["password"]

		token, err := service.Login(username, password)
		if err != nil {
			c.Status(fiber.StatusUnauthorized)
			return c.JSON(presenters.UserErrorResponse(err))
		}

		cookie := new(fiber.Cookie)
		cookie.Name = "jwt"
		cookie.Value = token
		cookie.HTTPOnly = true
		cookie.Secure = false
		cookie.SameSite = "Lax"
		cookie.Expires = time.Now().Add(24 * time.Hour)
		cookie.Path = "/"

		c.Cookie(cookie)

		return c.JSON(&fiber.Map{
			"status": true,
			"data": fiber.Map{
				"message": "login successful",
			},
			"error": nil,
		},
		)
	}
}

func Logout() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cookie := new(fiber.Cookie)
		cookie.Name = "jwt"
		cookie.Value = ""
		cookie.HTTPOnly = true
		cookie.Secure = false
		cookie.SameSite = "Lax"
		cookie.Expires = time.Now().Add(-1 * time.Hour)
		cookie.Path = "/"

		c.Cookie(cookie)

		return c.JSON(&fiber.Map{
			"status": true,
			"data": &fiber.Map{
				"message": "Logout Successful",
			},
			"error": nil,
		})
	}
}

func GetUser() fiber.Handler {
	return func(c *fiber.Ctx) error {
		userToken := c.Locals("user").(*jwt.Token)
		claims := userToken.Claims.(jwt.MapClaims)

		return c.JSON(&fiber.Map{
			"status": true,
			"data": fiber.Map{
				"user_id":  claims["user_id"],
				"username": claims["username"],
			},
			"error": nil,
		})
	}
}
