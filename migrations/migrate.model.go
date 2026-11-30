package migrations

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseModel struct {
	ID        uuid.UUID      `gorm:"primaryKey;column:id;type:uuid;default:gen_random_uuid()"`
	CreatedAt time.Time      `gorm:"autoCreateTime;not null;index;column:created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;not null;column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;column:deleted_at"`
}

func (b *BaseModel) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}

	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now()
	}

	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = time.Now()
	}

	return nil
}

func (b *BaseModel) BeforeUpdate(tx *gorm.DB) (err error) {
	b.UpdatedAt = time.Now()
	return nil
}
