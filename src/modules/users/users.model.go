package users

import (
	"go-mvc/migrations"
	"time"
)

type Role string
type UserStatus string

const (
	RoleStudent Role = "student"
	RoleTutor   Role = "tutor"
	RoleAdmin   Role = "admin"
	RoleFinance Role = "finance"
	RoleSupport Role = "support"

	StatusPending   UserStatus = "pending"
	StatusActive    UserStatus = "active"
	StatusSuspended UserStatus = "suspended"
)

var AllRoles = []Role{RoleStudent, RoleTutor, RoleAdmin, RoleFinance, RoleSupport}
var AllStatuses = []UserStatus{StatusPending, StatusActive, StatusSuspended}

type GradeLevel struct {
	ID        int    `gorm:"primaryKey;autoIncrement"`
	Name      string `gorm:"type:varchar(100);not null;uniqueIndex"`
	SortOrder int    `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (GradeLevel) TableName() string { return "grade_levels" }

type User struct {
	migrations.BaseModel
	Email        string     `gorm:"column:email;type:varchar(255);not null"`
	PasswordHash *string    `gorm:"column:password_hash;type:text"` // null = สมัครผ่าน OAuth
	FullName     string     `gorm:"column:full_name;type:varchar(255);not null"`
	Phone        *string    `gorm:"column:phone;type:varchar(30)"`
	AvatarURL    *string    `gorm:"column:avatar_url;type:text"`
	Role         Role       `gorm:"column:role;type:user_role;not null;default:student;index"`
	Status       UserStatus `gorm:"column:status;type:user_status;not null;default:pending;index"`
	GradeLevelID *int       `gorm:"column:grade_level_id;index"`

	// GradeLevel      *GradeLevel `gorm:"foreignKey:GradeLevelID;constraint:OnDelete:SET NULL"`
	BirthDate       *time.Time `gorm:"column:birth_date;type:date"`
	EmailVerifiedAt *time.Time `gorm:"column:email_verified_at;type:timestamp"`
	LastLoginAt     *time.Time `gorm:"column:last_login_at;type:timestamp"`
}

func (User) TableName() string { return "users" }
