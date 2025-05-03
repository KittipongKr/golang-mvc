package routes

import "github.com/gofiber/fiber/v2"

type FiberServer struct {
	address     *Server
	application *fiber.App
}

type Server struct {
	Host string
	Port string
}
