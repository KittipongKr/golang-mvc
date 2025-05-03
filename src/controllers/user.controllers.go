package controllers

import (
	"context"
	errs "go-mvc/pkg/errs"
	logs "go-mvc/pkg/logs"
	utils "go-mvc/pkg/utils"
	m "go-mvc/src/models"

	mongodb "go-mvc/src/repository/mongo"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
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

	if err := mongodb.Collections.Users.
		Find(
			context.Background(),
			bson.M{}).
		All(
			&resp,
		); err != nil {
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
	if err := mongodb.Collections.Users.
		Find(
			context.Background(),
			bson.M{"_id": objID}).
		One(
			&resp,
		); err != nil {
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, resp)
}

func UpdateUserEndpoint(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		logs.Error(errs.ErrMissingParams)
		return utils.Err(c, errs.ErrMissingParams)
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		log.Error(err)
		return utils.Err(c, errs.ErrBadRequest)
	}

	body := &m.User{}
	if err := c.BodyParser(body); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrBadRequest)
	}

	body.SetUpdateMeta()
	if err := mongodb.Collections.Users.
		UpdateOne(
			context.Background(),
			bson.M{"_id": objID},
			bson.M{"$set": body},
		); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, "success update user")
}

func DeleteUserEndpoint(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		log.Error(errs.ErrMissingParams)
		return utils.Err(c, errs.ErrMissingParams)
	}

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrBadRequest)
	}

	if err := mongodb.Collections.Users.
		Remove(
			context.Background(),
			bson.M{"_id": objID},
		); err != nil {
		logs.Error(err)
		return utils.Err(c, errs.ErrInternalServer)
	}

	return utils.Ok(c, "success delete user")
}
