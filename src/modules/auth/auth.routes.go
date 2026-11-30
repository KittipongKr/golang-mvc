package auth

import (
	"time"

	"go-mvc/pkg/errs"
	"go-mvc/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

// RegisterRoutes ผูก path /auth กับ controller
func RegisterRoutes(r fiber.Router, h *Controller) {
	g := r.Group("/auth")
	g.Post("/register", h.Register)
	g.Post("/login", loginLimiter(), h.Login)
}

// loginLimiter จำกัด 10 ครั้ง/นาที ต่อ IP (นับในหน่วยความจำของ process นี้)
// ถ้าอยู่หลัง reverse proxy ต้องตั้ง fiber ProxyHeader ให้ c.IP() เป็น IP จริงของผู้ใช้
func loginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        10,
		Expiration: time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return utils.Err(c, errs.App{
				Message:    "too many attempts, please try again later",
				StatusCode: fiber.StatusTooManyRequests,
			})
		},
	})
}
