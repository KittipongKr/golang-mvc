package routes

import (
	configs "go-mvc/src/configs"
	"go-mvc/src/infra/postgres"
	"go-mvc/src/modules/auth"
	"go-mvc/src/modules/users"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

// Routes ประกอบ dependency ของแต่ละ module แล้วผูก route (ต้อง postgres.Connect สำเร็จก่อน)
func Routes(conf *configs.Config) (*FiberServer, error) {
	tokens, err := auth.NewTokenIssuer(conf.Auth.JWTSecret, conf.Auth.AccessTTL)
	if err != nil {
		return nil, err
	}

	app := fiber.New()

	// app.Use(cors.New(cors.Config{
	// 	AllowOrigins:     allowcfg.AllowOrigin,
	// 	AllowHeaders:     allowcfg.AllowHeader,
	// 	AllowMethods:     allowcfg.AllowMethod,
	// 	AllowCredentials: allowcfg.AllowCretentials,
	// }))

	app.Use(logger.New())

	api := app.Group("/api")
	{
		webview := api.Group("/webview")
		{
			v1 := webview.Group("/v1")
			{

				usersSvc := users.NewService(users.NewPgRepository(postgres.DB()))

				auth.RegisterRoutes(
					v1,
					auth.NewController(auth.NewService(usersSvc, tokens)),
				)

				users.RegisterRoutes(
					v1,
					users.NewController(),
				)
			}

		}

		thirdparty := api.Group("/thirdparty")
		{
			v1 := thirdparty.Group("/v1")
			{
				_ = v1
			}
		}

	}

	return &FiberServer{
		application: app,
		address: &Server{
			Host: conf.Fiber.Host,
			Port: conf.Fiber.Port,
		},
	}, nil
}

func Launch(srv *FiberServer) error {
	return srv.application.Listen(srv.address.Host + ":" + srv.address.Port)
}
