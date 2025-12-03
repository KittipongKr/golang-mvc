package controllers

import (
	"context"
	errs "go-mvc/pkg/errs"
	logs "go-mvc/pkg/logs"
	utils "go-mvc/pkg/utils"
	m "go-mvc/src/models"

	mongodb "go-mvc/src/repository/mongo"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateUserEndpoint(c *fiber.Ctx) error {
	body := &m.User{}

	if err := c.BodyParser(body); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrBadRequest)
	}

	body.SetInsertMeta()
	if _, err := mongodb.Collections.Users.
		InsertOne(
			context.Background(),
			&body,
		); err != nil {
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, "success create user")
}
func GetUserEndpoint(c *fiber.Ctx) error {
	resp := []m.User{}

	ctx := context.Background()
	cursor, err := mongodb.Collections.Users.Find(ctx, bson.M{})
	if err != nil {
		return utils.Err(c, errs.ErrInternalServer)
	}

	if err := cursor.All(ctx, &resp); err != nil {
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, resp)
}
func GetUserByIdEndpoint(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return utils.Err(c, errs.ErrMissingParams)
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return utils.Err(c, errs.ErrBadRequest)
	}

	resp := &m.User{}
	ctx := context.Background()
	if err := mongodb.Collections.Users.FindOne(ctx, bson.M{"_id": objID}).Decode(resp); err != nil {
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, resp)
}
