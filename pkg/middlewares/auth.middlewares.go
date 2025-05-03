package middlewares

import (
	"go-mvc/pkg/errs"
	"go-mvc/pkg/logs"
	"go-mvc/pkg/utils"
	cfg "go-mvc/src/configs"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AuthToken() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get(cfg.HeaderAuthorization)

		if authHeader == "" {
			logs.Error(errs.ErrUnauthorized.Message)
			return utils.Err(c, errs.ErrUnauthorized)
		}

		if len(strings.Split(authHeader, cfg.BearerToken)) != 2 {
			logs.Error(errs.ErrInvalidToken.Message)
			return utils.Err(c, errs.ErrInvalidToken)
		}

		user, err := utils.ParseJWT(strings.Replace(authHeader, cfg.BearerToken, "", 1))
		if err != nil {
			logs.Error(err)
			return utils.Err(c, errs.ErrUnauthorized)
		}

		c.Locals(cfg.UserLocal, user)
		return c.Next()
	}
}
