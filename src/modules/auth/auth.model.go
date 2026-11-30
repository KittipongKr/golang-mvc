package auth

import (
	"time"

	"github.com/google/uuid"
)

type OAuthProvider string

const (
	ProviderGoogle OAuthProvider = "google"
	ProviderLine   OAuthProvider = "line"
)

// OAuthAccount ตรงกับตาราง oauth_accounts
type OAuthAccount struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Provider       OAuthProvider
	ProviderUserID string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type TokenType string

const (
	TokenEmailVerify   TokenType = "email_verify"
	TokenPasswordReset TokenType = "password_reset"
)

// AuthToken ตรงกับตาราง auth_tokens: token ใช้ครั้งเดียว เก็บเฉพาะ hash (ห้ามเก็บ token จริง)
type AuthToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Type      TokenType
	TokenHash string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type ConsentType string

const (
	ConsentTerms    ConsentType = "terms"
	ConsentPrivacy  ConsentType = "privacy"
	ConsentGuardian ConsentType = "guardian"
)

// Consent ตรงกับตาราง consents (PDPA): บันทึกว่ายอมรับเอกสารเวอร์ชันไหนเมื่อไร
// TODO: ย้ายไป module privacy เมื่อทำเรื่อง PDPA
type Consent struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	Type         ConsentType
	Version      string
	AcceptedAt   time.Time
	GuardianName *string // กรณีอายุ < 18 ปี
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

type DeletionStatus string

const (
	DeletionRequested  DeletionStatus = "requested"
	DeletionProcessing DeletionStatus = "processing"
	DeletionDone       DeletionStatus = "done"
	DeletionRejected   DeletionStatus = "rejected"
)

// DataDeletionRequest ตรงกับตาราง data_deletion_requests (PDPA)
// TODO: ย้ายไป module privacy เมื่อทำเรื่อง PDPA
type DataDeletionRequest struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Status      DeletionStatus
	RequestedAt time.Time
	DueAt       time.Time // ครบกำหนดตอบตาม PDPA
	HandledBy   *uuid.UUID
	HandledAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
