package auth

import (
	"time"

	"cli-login-system/internal/models"
)

// IsLocked checks whether the user account is currently locked out.
// Returns a boolean flag and the time until which the account remains locked.
func IsLocked(user *models.User) (bool, time.Time) {
	if user.LockedUntil != nil {
		now := time.Now().UTC()
		if user.LockedUntil.After(now) {
			return true, *user.LockedUntil
		}
	}
	return false, time.Time{}
}

// IncrementFailedAttempts increments the user's failed login attempt count in-memory.
// If failed attempts reach or exceed maxAttempts, the account is locked until UTC now + lockoutDuration.
func IncrementFailedAttempts(user *models.User, maxAttempts int, lockoutDuration time.Duration) {
	user.FailedAttempts++
	if user.FailedAttempts >= maxAttempts {
		lockedUntil := time.Now().UTC().Add(lockoutDuration)
		user.LockedUntil = &lockedUntil
	}
}

// ResetFailedAttempts clears the user's failed login attempts and unlocks the account in-memory.
func ResetFailedAttempts(user *models.User) {
	user.FailedAttempts = 0
	user.LockedUntil = nil
}
