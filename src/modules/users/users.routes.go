package users

import "github.com/gofiber/fiber/v2"

// TODO: ใส่ middleware ตรวจ token และ RBAC (admin จัดการได้ทั้งหมด, ผู้ใช้แก้ได้เฉพาะของตัวเอง) เมื่อทำ module auth
func RegisterRoutes(r fiber.Router, h *Controller) {
	g := r.Group("/users")
	g.Post("/", h.Create)
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Patch("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}
