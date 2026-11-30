package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"go-mvc/pkg/errs"
	"go-mvc/src/modules/users"

	"github.com/google/uuid"
)

var (
	// ErrInvalidCredentials ใช้ข้อความเดียวกันทั้งกรณี email ไม่มีและรหัสผ่านผิด (กันเดาว่า email ไหนมีในระบบ)
	ErrInvalidCredentials = errs.App{Message: "invalid email or password", StatusCode: http.StatusUnauthorized}
	// ErrAccountInactive คืนหลังรหัสผ่านถูกแล้วเท่านั้น (บัญชี pending / suspended)
	ErrAccountInactive = errs.App{Message: "account is not active", StatusCode: http.StatusForbidden}
)

// UserStore คือสิ่งที่ auth ต้องการจาก module users (ประกาศฝั่งผู้ใช้) *users.Service ทำตามนี้
type UserStore interface {
	Create(ctx context.Context, in users.CreateInput) (*users.User, error)
	FindByEmail(ctx context.Context, email string) (*users.User, error)
	TouchLastLogin(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	users  UserStore
	tokens *TokenIssuer
	now    func() time.Time
}

func NewService(us UserStore, tokens *TokenIssuer) *Service {
	return &Service{users: us, tokens: tokens, now: time.Now}
}

// Register สมัครสมาชิกใหม่: ตรวจข้อมูล → hash รหัสผ่าน (argon2id) → สร้างผู้ใช้ role student
// email ซ้ำคืน users.ErrEmailTaken (409)
func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	now := s.now()

	birth, err := req.Validate(now)
	if err != nil {
		return nil, err
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	u, err := s.users.Create(ctx, users.CreateInput{
		Email:        req.Email,
		PasswordHash: &hash,
		FullName:     req.FullName,
		BirthDate:    &birth,
		Role:         users.RoleStudent,
		// ตาม DBML default คือ active (ยังไม่มีขั้นตอนยืนยัน email ถ้าทำแล้วให้เปลี่ยนเป็น StatusPending)
		Status: users.StatusActive,
	})
	if err != nil {
		return nil, err
	}

	return &RegisterResponse{
		ID:        u.ID,
		Email:     u.Email,
		FullName:  u.FullName,
		BirthDate: birth.Format(birthDateLayout),
		Role:      string(u.Role),
		Status:    string(u.Status),
		IsMinor:   ageOn(birth, dateOnly(now)) < adultAge,
		CreatedAt: u.CreatedAt,
	}, nil
}

// dummyHash ใช้เทียบรหัสผ่านเมื่อไม่พบผู้ใช้ เพื่อให้เวลาตอบใกล้เคียงกรณีพบผู้ใช้ (กัน timing attack เดา email)
var dummyHash = sync.OnceValue(func() string {
	h, _ := hashPassword("dummy-password-for-timing")
	return h
})

// Login ตรวจ email / รหัสผ่าน แล้วออก access token (JWT)
// ผิดทุกกรณีของ credentials คืน ErrInvalidCredentials (401) บัญชีไม่ active คืน ErrAccountInactive (403)
func (s *Service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	u, err := s.users.FindByEmail(ctx, req.Email)
	if errors.Is(err, users.ErrNotFound) {
		_, _ = verifyPassword(req.Password, dummyHash())
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if u.PasswordHash == nil { // บัญชีที่สมัครผ่าน social login อย่างเดียว ยังไม่มีรหัสผ่าน
		_, _ = verifyPassword(req.Password, dummyHash())
		return nil, ErrInvalidCredentials
	}

	ok, err := verifyPassword(req.Password, *u.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}
	if u.Status != users.StatusActive {
		return nil, ErrAccountInactive
	}

	token, err := s.tokens.Issue(u.ID, string(u.Role), s.now())
	if err != nil {
		return nil, err
	}

	// บันทึกเวลา login ล้มเหลวได้ ไม่ควรทำให้ login ไม่ผ่าน
	if err := s.users.TouchLastLogin(ctx, u.ID); err != nil {
		log.Printf("auth: touch last login: %v", err)
	}

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.tokens.TTL().Seconds()),
		User: LoginUser{
			ID:       u.ID,
			Email:    u.Email,
			FullName: u.FullName,
			Role:     string(u.Role),
		},
	}, nil
}
