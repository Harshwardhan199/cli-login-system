package repository

import (
	"errors"
	"time"

	"cli-login-system/internal/models"

	"gorm.io/gorm"
)

// SessionRepository provides concrete database access methods for Session entities.
type SessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository constructs a new SessionRepository instance.
func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create inserts a new session record into the database.
func (r *SessionRepository) Create(session *models.Session) error {
	return r.db.Create(session).Error
}

// FindByToken retrieves a session by its token string, preloading the associated User entity.
// Returns gorm.ErrRecordNotFound if the session does not exist.
func (r *SessionRepository) FindByToken(token string) (*models.Session, error) {
	var session models.Session
	err := r.db.Preload("User").Where("token = ?", token).First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &session, nil
}

// Delete removes a session record by its token string.
func (r *SessionRepository) Delete(token string) error {
	return r.db.Where("token = ?", token).Delete(&models.Session{}).Error
}

// DeleteExpired removes all session records where ExpiresAt is before current UTC time.
func (r *SessionRepository) DeleteExpired() error {
	now := time.Now().UTC()
	return r.db.Where("expires_at < ?", now).Delete(&models.Session{}).Error
}
