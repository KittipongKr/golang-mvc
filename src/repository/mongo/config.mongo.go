package mongodb

import (
	"context"
	"errors"
	"fmt"
	cfg "go-mvc/src/configs"
	"log"

	"github.com/qiniu/qmgo"
)

var Collections *MongoCollections

func Connect(cfg *cfg.MongoCfg) error {
	if !allSet(cfg.MongoHost, cfg.MongoPort, cfg.MongoBase) {
		return errors.New("missing mongo config")
	}

	ctx := context.Background()
	uri := fmt.Sprintf("mongodb://%s:%s", cfg.MongoHost, cfg.MongoPort)
	client, err := qmgo.NewClient(ctx, &qmgo.Config{
		Uri: uri,
	})
	if err != nil {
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
