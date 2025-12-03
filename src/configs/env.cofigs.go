package configs

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var Cfgs *Configs

func LoadEnv() error {
	if err := godotenv.Load(".env.example"); err != nil {
		log.Println(err)
	}

	cretential, err := strconv.ParseBool(os.Getenv("ALLOW_CRETENTIALS"))
	if err != nil {
		return err
	}

	Cfgs = &Configs{
		Fiber: FiberCfg{
			Host: os.Getenv("FIBER_HOST"),
			Port: os.Getenv("FIBER_PORT"),
		},
		Allowed: AllowedCfg{
			AllowOrigin:      os.Getenv("ALLOW_ORIGIN"),
			AllowHeader:      os.Getenv("ALLOW_HEADER"),
			AllowMethod:      os.Getenv("ALLOW_METHOD"),
			AllowCretentials: cretential,
		},
		Mongo: MongoCfg{
			MongoHost: os.Getenv("MONGO_HOST"),
			MongoPort: os.Getenv("MONGO_PORT"),
			MongoBase: os.Getenv("MONGO_BASE"),
		},
		Redis: RedisCfg{
			RedisHost: os.Getenv("REDIS_HOST"),
			RedisPort: os.Getenv("REDIS_PORT"),
		},
		Key: KeyCfg{
			HmacSecret: os.Getenv("HMAC_SECRET"),
		},
	}

	log.Println("success load env")
	return nil
}
