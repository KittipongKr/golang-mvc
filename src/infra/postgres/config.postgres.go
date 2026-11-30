package postgres

import (
	"context"
	"errors"
	"fmt"
	conf "go-mvc/src/configs"
	"go-mvc/src/modules/users"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	gormpostgres "gorm.io/driver/postgres"
)

var Pool *pgxpool.Pool

// // DSN สร้าง connection string (ใช้ร่วมกับคำสั่ง migrate)
func DSN(c *conf.Postgresconf) string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   c.Host + ":" + c.Port,
		Path:   c.Database,
	}).String()
}

func Connect(c *conf.Postgresconf) error {
	if c.Host == "" || c.Port == "" || c.User == "" || c.Database == "" {
		return errors.New("missing postgres config")
	}

	poolCfg, err := pgxpool.ParseConfig(DSN(c))
	if err != nil {
		return fmt.Errorf("parse postgres config: %w", err)
	}
	poolCfg.MaxConns = 10
	poolCfg.MaxConnLifetime = time.Hour
	poolCfg.MaxConnIdleTime = 30 * time.Minute

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return fmt.Errorf("create postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("ping postgres: %w", err)
	}

	Pool = pool
	log.Println("✅ success connect postgres")
	return nil
}

type enumDef struct {
	Name   string
	Values []string
}

func Migrate(db *gorm.DB) error {
	if err := createEnums(db); err != nil {
		return err
	}
	if err := db.AutoMigrate(&users.User{}); err != nil {
		return fmt.Errorf("automigrate: %w", err)
	}

	// 3) index ที่ tag ของ GORM แสดงไม่ได้: email ซ้ำไม่ได้ (ไม่สนตัวพิมพ์) เฉพาะแถวที่ยังไม่ถูกลบ
	if err := db.Exec(`
		CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_active
		ON users (lower(email)) WHERE deleted_at IS NULL`).Error; err != nil {
		return fmt.Errorf("create users email index: %w", err)
	}

	return nil
}

// Status แสดงตารางทั้งหมดใน schema public
func Status() error {
	if Pool == nil {
		return errors.New("postgres not connected: call Connect first")
	}
	rows, err := Pool.Query(context.Background(),
		`SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY tablename`)
	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}
	defer rows.Close()

	n := 0
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		fmt.Println(" -", name)
		n++
	}
	fmt.Printf("%d tables\n", n)
	return rows.Err()
}

func NewGorm() (*gorm.DB, error) {
	if Pool == nil {
		return nil, errors.New("postgres not connected: call Connect first")
	}
	sqlDB := stdlib.OpenDBFromPool(Pool)

	db, err := gorm.Open(gormpostgres.New(gormpostgres.Config{Conn: sqlDB}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("open gorm: %w", err)
	}
	return db, nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}

func vals[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

func createEnums(db *gorm.DB) error {
	enums := []enumDef{
		{"user_role", vals(users.AllRoles)},
		{"user_status", vals(users.AllStatuses)},
	}
	for _, e := range enums {
		q := fmt.Sprintf(`DO $$ BEGIN
			CREATE TYPE %s AS ENUM ('%s');
		EXCEPTION WHEN duplicate_object THEN NULL; END $$;`,
			e.Name, strings.Join(e.Values, "','"))
		if err := db.Exec(q).Error; err != nil {
			return fmt.Errorf("create enum %s: %w", e.Name, err)
		}
	}
	return nil
}
