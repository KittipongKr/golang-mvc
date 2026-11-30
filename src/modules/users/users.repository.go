package users

import (
	"context"
	"errors"
	"net/http"

	"go-mvc/pkg/errs"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	// ErrEmailTaken คืนเมื่อ email ซ้ำกับผู้ใช้ที่ยังไม่ถูกลบ (ชน unique index uq_users_email_active)
	ErrEmailTaken = errs.App{Message: "email already registered", StatusCode: http.StatusConflict}

	// ErrNotFound คืนเมื่อไม่พบผู้ใช้ (หรือถูก soft delete แล้ว)
	ErrNotFound = errors.New("user not found")
)

// DB คือสิ่งที่ repository ต้องการจาก Postgres
// ประกาศไว้ที่นี่เอง (ไม่ import package postgres) เพราะ postgres import users อยู่แล้ว ถ้า import กลับจะเกิด import cycle
// postgres.DB() / pgxpool.Pool / pgx.Tx ใช้แทนกันได้ เพราะมีเมธอดตรงกัน
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// PgRepository คือ SQL ของตาราง users บน Postgres
type PgRepository struct {
	db DB
}

func NewPgRepository(db DB) *PgRepository {
	return &PgRepository{db: db}
}

// Create เพิ่มผู้ใช้ใหม่ แล้วเติม ID / CreatedAt / UpdatedAt กลับเข้า u
// created_at / updated_at ใส่เองด้วย now() เพราะ GORM ไม่ได้สร้าง default ให้ที่ระดับ DB
func (r *PgRepository) Create(ctx context.Context, u *User) error {
	const q = `
		INSERT INTO users (email, password_hash, full_name, birth_date, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, now(), now())
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(ctx, q,
		u.Email, u.PasswordHash, u.FullName, u.BirthDate, string(u.Role), string(u.Status),
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

// FindByEmail หาผู้ใช้ที่ยังไม่ถูกลบจาก email (ไม่สนตัวพิมพ์) คืนเฉพาะฟิลด์ที่ใช้ตอนยืนยันตัวตน
func (r *PgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	const q = `
		SELECT id, email, password_hash, full_name, role::text, status::text
		FROM users
		WHERE lower(email) = lower($1) AND deleted_at IS NULL`

	var (
		u            User
		role, status string
	)
	err := r.db.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &role, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role, u.Status = Role(role), UserStatus(status)
	return &u, nil
}

// TouchLastLogin บันทึกเวลา login ล่าสุด
func (r *PgRepository) TouchLastLogin(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET last_login_at = now(), updated_at = now() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}
