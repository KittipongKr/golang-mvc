package auth

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"go-mvc/pkg/errs"

	"github.com/google/uuid"
)

const (
	birthDateLayout = "2006-01-02"

	minPasswordLen = 8
	maxPasswordLen = 128
	maxFullNameLen = 150
	maxEmailLen    = 255
	maxAge         = 120
	adultAge       = 18
)

// RegisterRequest คือ body ของ POST /auth/register
// ไม่รับ role / status จาก client: ผู้สมัครใหม่เป็น student เสมอ
type RegisterRequest struct {
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	BirthDate string `json:"birth_date"` // YYYY-MM-DD
}

// RegisterResponse ไม่มี password / hash
type RegisterResponse struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	BirthDate string    `json:"birth_date"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	IsMinor   bool      `json:"is_minor"` // อายุ < 18: ต้องมีความยินยอมผู้ปกครองตาม PDPA (ยังไม่ทำ)
	CreatedAt time.Time `json:"created_at"`
}

// LoginRequest คือ body ของ POST /auth/login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginUser คือข้อมูลผู้ใช้ที่ตอบกลับตอน login (ไม่มี hash)
type LoginUser struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"` // Bearer
	ExpiresIn   int       `json:"expires_in"` // วินาที
	User        LoginUser `json:"user"`
}

// Validate ตัดช่องว่าง / แปลง email เป็นตัวพิมพ์เล็ก ไม่ตรวจรูปแบบ email (ผิดก็แค่ไม่พบผู้ใช้)
// ค่าที่ยาวเกินจริงถือว่า credentials ผิดทันที จะได้ไม่เสียเวลา hash
func (r *LoginRequest) Validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if r.Email == "" {
		return validationError("email", "required")
	}
	if r.Password == "" {
		return validationError("password", "required")
	}
	if len(r.Email) > maxEmailLen || utf8.RuneCountInString(r.Password) > maxPasswordLen {
		return ErrInvalidCredentials
	}
	return nil
}

func validationError(field, msg string) error {
	e := errs.ErrValidationFailed
	e.Message = field + ": " + msg
	return e
}

// Validate ตัดช่องว่าง / แปลง email เป็นตัวพิมพ์เล็กใน r แล้วตรวจทุกฟิลด์
// คืนวันเกิดที่ parse แล้ว เมื่อไม่ผ่านคืน errs.App (422)
func (r *RegisterRequest) Validate(now time.Time) (time.Time, error) {
	r.FullName = strings.TrimSpace(r.FullName)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.BirthDate = strings.TrimSpace(r.BirthDate)

	// full_name
	if n := utf8.RuneCountInString(r.FullName); n == 0 {
		return time.Time{}, validationError("full_name", "required")
	} else if n > maxFullNameLen {
		return time.Time{}, validationError("full_name", "must be at most 150 characters")
	}

	// email
	if r.Email == "" {
		return time.Time{}, validationError("email", "required")
	}
	if len(r.Email) > maxEmailLen || !validEmail(r.Email) {
		return time.Time{}, validationError("email", "invalid email address")
	}

	// password (ไม่ trim: ช่องว่างเป็นส่วนหนึ่งของรหัสผ่านได้)
	if n := utf8.RuneCountInString(r.Password); n < minPasswordLen {
		return time.Time{}, validationError("password", "must be at least 8 characters")
	} else if n > maxPasswordLen {
		return time.Time{}, validationError("password", "must be at most 128 characters")
	}

	// birth_date
	if r.BirthDate == "" {
		return time.Time{}, validationError("birth_date", "required")
	}
	birth, err := time.ParseInLocation(birthDateLayout, r.BirthDate, time.UTC)
	if err != nil {
		return time.Time{}, validationError("birth_date", "must be a valid date in YYYY-MM-DD format")
	}
	today := dateOnly(now)
	if birth.After(today) || ageOn(birth, today) > maxAge {
		return time.Time{}, validationError("birth_date", "invalid date of birth")
	}

	return birth, nil
}

// validEmail รับเฉพาะรูปแบบ user@domain.tld (ไม่รับรูปแบบ "Name <user@domain>")
func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return false
	}
	at := strings.LastIndex(s, "@")
	domain := s[at+1:]
	return at > 0 && strings.Contains(domain, ".") && !strings.HasSuffix(domain, ".")
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ageOn คำนวณอายุเต็มปี ณ วัน today
func ageOn(birth, today time.Time) int {
	age := today.Year() - birth.Year()
	if today.Month() < birth.Month() || (today.Month() == birth.Month() && today.Day() < birth.Day()) {
		age--
	}
	return age
}
