package models

import "time"

// User represents a system user entity stored in the database.
type User struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Username       string     `gorm:"uniqueIndex;not null" json:"username"`
	PasswordHash   string     `gorm:"not null" json:"-"`
	CreatedAt      time.Time  `gorm:"not null" json:"created_at"`
	LastLogin      *time.Time `json:"last_login"`
	MFAEnabled     bool       `gorm:"default:false;not null" json:"mfa_enabled"`
	MFASecret      string     `json:"-"`
	FailedAttempts int        `gorm:"default:0;not null" json:"failed_attempts"`
	LockedUntil    *time.Time `json:"locked_until"`
}
