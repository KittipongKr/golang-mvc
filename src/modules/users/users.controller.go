package users

import "github.com/gofiber/fiber/v2"

type Controller struct {
}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) Create(ctx *fiber.Ctx) error {
	return nil
}
func (c *Controller) List(ctx *fiber.Ctx) error {
	return nil
}
func (c *Controller) Get(ctx *fiber.Ctx) error {
	return nil
}
func (c *Controller) Update(ctx *fiber.Ctx) error {
	return nil
}
func (c *Controller) Delete(ctx *fiber.Ctx) error {
	return nil
}
