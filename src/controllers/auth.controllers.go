package controllers

import (
	"context"
	"time"

	errs "go-mvc/pkg/errs"
	logs "go-mvc/pkg/logs"
	utils "go-mvc/pkg/utils"
	cfg "go-mvc/src/configs"
	m "go-mvc/src/models"
	mongodb "go-mvc/src/repository/mongo"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func AuthEndpoint(c *fiber.Ctx) error {
	body := &m.User{}
	if err := c.BodyParser(body); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrBadRequest)
	}

	if body.Email == "" || body.Password == "" {
		logs.Error(errs.ErrBadRequest.Message)
		return utils.Err(c, errs.ErrBadRequest)
	}

	user := &m.User{}
	if err := mongodb.Collections.Users.
		Find(
			context.Background(),
			bson.M{
				"email":    body.Email,
				"password": body.Password,
			}).
		One(
			&user,
		); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrUnauthorized)
	}

	mapUser := map[string]interface{}{
		"id":    user.Oid,
		"email": user.Email,
		"exp":   time.Now().Add(time.Minute * 15).Unix(),
	}

	accessToken, err := utils.GenerateJWT(mapUser)
	if err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrInternalServer)
	}

	mapUser["exp"] = time.Now().Add(time.Hour * 1).Unix()

	refreshToken, err := utils.GenerateJWT(mapUser)
	if err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, map[string]interface{}{
		"access_token":  accessToken,
		"refrest_token": refreshToken,
	})
}

func UserParamsEndpoint(c *fiber.Ctx) error {
	return utils.Ok(c, c.Locals(cfg.UserLocal))
}
