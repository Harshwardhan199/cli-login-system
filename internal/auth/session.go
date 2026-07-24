package auth

import (
	"errors"
	"time"

	"cli-login-system/internal/models"
	"cli-login-system/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrSessionExpired  = errors.New("session has expired")
	ErrSessionNotFound = errors.New("session not found")
)

// CreateSession cleans up expired sessions, creates a new database-backed session token, and persists it.
func CreateSession(repo *repository.SessionRepository, userID uint, timeout time.Duration) (*models.Session, error) {
	// Clean up expired sessions first
	_ = repo.DeleteExpired()

	now := time.Now().UTC()
	session := &models.Session{
		UserID:    userID,
		Token:     uuid.New().String(),
		CreatedAt: now,
		ExpiresAt: now.Add(timeout),
	}

	if err := repo.Create(session); err != nil {
		return nil, err
	}

	return session, nil
}

// ValidateSession retrieves a session by token, verifies its expiration, and deletes expired sessions on access.
func ValidateSession(repo *repository.SessionRepository, token string) (*models.Session, error) {
	session, err := repo.FindByToken(token)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	now := time.Now().UTC()
	if !session.ExpiresAt.After(now) {
		// Session has expired: remove it from database and return explicit error
		_ = repo.Delete(token)
		return nil, ErrSessionExpired
	}

	return session, nil
}

// DestroySession removes the session associated with the provided token.
func DestroySession(repo *repository.SessionRepository, token string) error {
	return repo.Delete(token)
}
