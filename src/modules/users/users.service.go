package users

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Repository คือสิ่งที่ service ต้องการ (ประกาศฝั่งผู้ใช้) PgRepository ทำตามนี้
type Repository interface {
	Create(ctx context.Context, u *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	TouchLastLogin(ctx context.Context, id uuid.UUID) error
}

// CreateInput คือข้อมูลที่ใช้สร้างผู้ใช้ ผู้เรียก (เช่น auth) เป็นคนกำหนด role / status
type CreateInput struct {
	Email        string
	PasswordHash *string // nil = ผู้ใช้ที่สมัครผ่าน OAuth
	FullName     string
	BirthDate    *time.Time
	Role         Role
	Status       UserStatus
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*User, error) {
	u := &User{
		Email:        in.Email,
		PasswordHash: in.PasswordHash,
		FullName:     in.FullName,
		BirthDate:    in.BirthDate,
		Role:         in.Role,
		Status:       in.Status,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// FindByEmail คืน ErrNotFound ถ้าไม่พบ
func (s *Service) FindByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.FindByEmail(ctx, email)
}

func (s *Service) TouchLastLogin(ctx context.Context, id uuid.UUID) error {
	return s.repo.TouchLastLogin(ctx, id)
}
