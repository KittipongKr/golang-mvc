package mongodb

import (
	"context"
	"errors"
	"fmt"
	"go-mvc/pkg/logs"
	cfg "go-mvc/src/configs"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Collections *MongoCollections

func Connect(cfg *cfg.MongoCfg) error {
	if !allSet(cfg.MongoHost, cfg.MongoPort, cfg.MongoBase) {
		return errors.New("missing mongo config")
	}

	ctx := context.Background()
	uri := fmt.Sprintf("mongodb://%s:%s", cfg.MongoHost, cfg.MongoPort)
	clientOptions := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		logs.Error(err)
		return err
	}
	db := client.Database(cfg.MongoBase)
	Collections = &MongoCollections{
		Users: db.Collection("users"),
	}

	log.Println("success connect mongodb")
	return nil
}

func allSet(values ...string) bool {
	for _, v := range values {
		if v == "" {
			return false
		}
	}
	return true
}
