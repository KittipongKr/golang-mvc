package configs

import "time"

type Config struct {
	Fiber    Fiberconf    `mapstructure:"server"`
	Postgres Postgresconf `mapstructure:"postgres"`
	Auth     Authconf     `mapstructure:"auth"`
}

// Authconf: ค่าสำหรับออก/ตรวจ access token (JWT)
type Authconf struct {
	JWTSecret string        `mapstructure:"jwt_secret"` // อย่างน้อย 32 ตัวอักษร
	AccessTTL time.Duration `mapstructure:"access_ttl"` // เช่น 1h (ว่าง = 1h)
}

type Fiberconf struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type Postgresconf struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"db"`
}
