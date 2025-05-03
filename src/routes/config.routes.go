package routes

import (
	"go-mvc/pkg/middlewares"
	cfg "go-mvc/src/configs"
	c "go-mvc/src/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func Routes(servcfg *cfg.FiberCfg, allowcfg *cfg.AllowedCfg) *FiberServer {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowcfg.AllowOrigin,
		AllowHeaders:     allowcfg.AllowHeader,
		AllowMethods:     allowcfg.AllowMethod,
		AllowCredentials: allowcfg.AllowCretentials,
	}))

	app.Use(logger.New())

	api := app.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			auth := v1.Group("/auth")
			{
				auth.Post("/", c.AuthEndpoint)
				auth.Get("/",
					middlewares.AuthToken(),
					c.UserParamsEndpoint)
			}
			users := v1.Group("/users")
			{
				users.Post("/", c.CreateUserEndpoint)
				users.Get("/", c.GetUserEndpoint)
				users.Get("/:id", c.GetUserByIdEndpoint)
				users.Put("/:id", c.UpdateUserEndpoint)
				users.Delete("/:id", c.DeleteUserEndpoint)
			}
		}

	}

	return &FiberServer{
		application: app,
		address: &Server{
			Host: servcfg.Host,
			Port: servcfg.Port,
		},
	}
}

func Launch(srv *FiberServer) error {
	return srv.application.Listen(srv.address.Host + ":" + srv.address.Port)
}
