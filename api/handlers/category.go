package handlers

import (
	"todo-api/api/presenters"
	"todo-api/entities"
	"todo-api/usecases/category"

	"github.com/gofiber/fiber/v2"
)

func AddCategory(service category.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		input := new(entities.Category)
		if err := c.BodyParser(input); err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		category, err := service.CreateCategory(input)
		if err != nil {
			c.Status(fiber.StatusInternalServerError)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		return c.JSON(presenters.CategorySuccessResponse(category))
	}
}

func GetCategoryByID(service category.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		categoryID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		category, err := service.GetCategoryByID(uint(categoryID))
		if err != nil {
			c.Status(fiber.StatusNotFound)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		return c.JSON(presenters.CategorySuccessResponse(category))
	}
}

func GetCategoriesByUserID(service category.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Params("user_id")

		categories, err := service.GetCategoriesByUserID(userID)
		if err != nil {
			c.Status(fiber.StatusNotFound)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		return c.JSON(presenters.CategoriesSuccessResponse(categories))
	}
}

func UpdateCategory(service category.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		categoryID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}
		input := new(entities.Category)
		if err := c.BodyParser(input); err != nil {
			return err
		}

		category, err := service.UpdateCategory(uint(categoryID), input)
		if err != nil {
			c.Status(fiber.StatusNotFound)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		return c.JSON(presenters.CategorySuccessResponse(category))
	}
}

func DeleteCategory(service category.Service) fiber.Handler {
	return func(c *fiber.Ctx) error {
		categoryID, err := c.ParamsInt("id")
		if err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		if err := service.DeleteCategory(uint(categoryID)); err != nil {
			c.Status(fiber.StatusBadRequest)
			return c.JSON(presenters.CategoryErrorResponse(err))
		}

		return c.JSON(&fiber.Map{
			"status": true,
			"data": &fiber.Map{
				"message": "Category deleted successfully",
			},
			"error": nil,
		})
	}
}
