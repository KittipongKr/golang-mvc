package auth

import (
	"errors"
	"log"

	"go-mvc/pkg/errs"
	"go-mvc/pkg/utils"

	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	svc *Service
}

func NewController(svc *Service) *Controller {
	return &Controller{svc: svc}
}

// Register  POST /auth/register
func (c *Controller) Register(ctx *fiber.Ctx) error {
	var req RegisterRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.Err(ctx, errs.ErrBadRequest)
	}

	res, err := c.svc.Register(ctx.UserContext(), &req)
	if err != nil {
		return respondErr(ctx, err)
	}
	return utils.Created(ctx, res)
}

// Login  POST /auth/login
func (c *Controller) Login(ctx *fiber.Ctx) error {
	var req LoginRequest
	if err := ctx.BodyParser(&req); err != nil {
		return utils.Err(ctx, errs.ErrBadRequest)
	}

	res, err := c.svc.Login(ctx.UserContext(), &req)
	if err != nil {
		return respondErr(ctx, err)
	}
	return utils.Ok(ctx, res)
}

// respondErr แปลง error จาก service เป็น response: errs.App ตอบตามนั้น อื่น ๆ ตอบ 500 (ไม่เปิดรายละเอียดให้ client)
func respondErr(ctx *fiber.Ctx, err error) error {
	var appErr errs.App
	if errors.As(err, &appErr) {
		return utils.Err(ctx, appErr)
	}
	log.Printf("auth: %v", err)
	return utils.Err(ctx, errs.ErrInternalServer)
}
