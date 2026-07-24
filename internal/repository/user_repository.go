package repository

import (
	"errors"

	"cli-login-system/internal/models"

	"gorm.io/gorm"
)

// UserRepository provides concrete database access methods for User entities.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository constructs a new UserRepository instance.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts a new user record into the database.
func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

// FindByUsername fetches a user by their unique username.
// Returns gorm.ErrRecordNotFound if the user does not exist.
func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}

// GetByID fetches a user by their primary key ID.
// Returns gorm.ErrRecordNotFound if the user does not exist.
func (r *UserRepository) GetByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}
	return &user, nil
}

// Update updates an existing user record in the database.
func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}
