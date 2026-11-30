package utils

import (
	e "go-mvc/pkg/errs"

	"github.com/gofiber/fiber/v2"
)

func Ok(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"data":    data,
		"message": nil,
		"code":    fiber.StatusOK,
	})
}

func Err(c *fiber.Ctx, errs e.App) error {
	return c.Status(errs.StatusCode).JSON(fiber.Map{
		"status":  "error",
		"data":    nil,
		"message": errs.Message,
		"code":    errs.StatusCode,
	})
}

func Created(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"data":    data,
		"message": nil,
		"code":    fiber.StatusCreated,
	})
}
