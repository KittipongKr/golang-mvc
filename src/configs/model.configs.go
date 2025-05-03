package configs

type Configs struct {
	Fiber   FiberCfg
	Allowed AllowedCfg
	Mongo   MongoCfg
	Redis   RedisCfg
	Key     KeyCfg
}

type FiberCfg struct {
	Host string
	Port string
}

type AllowedCfg struct {
	AllowOrigin      string
	AllowHeader      string
	AllowMethod      string
	AllowCretentials bool
}

type MongoCfg struct {
	MongoHost string
	MongoPort string
	MongoBase string
}

type RedisCfg struct {
	RedisHost string
	RedisPort string
}

type KeyCfg struct {
	HmacSecret string
}
