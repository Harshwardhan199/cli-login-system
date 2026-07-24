package auth

import (
	"errors"
	"fmt"
	"time"

	"cli-login-system/internal/config"
	"cli-login-system/internal/mfa"
	"cli-login-system/internal/models"
	"cli-login-system/internal/repository"

	"gorm.io/gorm"
)

var (
	ErrUserAlreadyExists  = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrAccountLocked      = errors.New("account is locked due to too many failed attempts")
	ErrInvalidOTP         = errors.New("invalid multi-factor authentication code")
	ErrMFANotEnabled      = errors.New("multi-factor authentication is not enabled")
)

// LoginResult contains authentication status after initial credential verification.
type LoginResult struct {
	User        *models.User
	MFARequired bool
}

// AuthService coordinates application authentication, user account operations, lockout policies, and sessions.
type AuthService struct {
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
	cfg         *config.Config
}

// NewAuthService constructs a new AuthService instance.
func NewAuthService(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository, cfg *config.Config) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		cfg:         cfg,
	}
}

// Register creates a new user after checking password policy and username availability.
func (s *AuthService) Register(username, password string) (*models.User, error) {
	if username == "" {
		return nil, errors.New("username cannot be empty")
	}

	if err := ValidatePasswordComplexity(password); err != nil {
		return nil, err
	}

	existing, err := s.userRepo.FindByUsername(username)
	if err == nil && existing != nil {
		return nil, ErrUserAlreadyExists
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hashedPassword, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Username:     username,
		PasswordHash: hashedPassword,
		CreatedAt:    time.Now().UTC(),
		MFAEnabled:   false,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to save user: %w", err)
	}

	return user, nil
}

// Login verifies credentials, handles lockout state updates, and returns a LoginResult.
// Note: A session is never created until all authentication factors (including MFA if enabled) have succeeded.
func (s *AuthService) Login(username, password string) (*LoginResult, *models.Session, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	locked, lockedUntil := IsLocked(user)
	if locked {
		remaining := time.Until(lockedUntil).Round(time.Second)
		return nil, nil, fmt.Errorf("%w; please try again in %v", ErrAccountLocked, remaining)
	}

	if err := VerifyPassword(user.PasswordHash, password); err != nil {
		IncrementFailedAttempts(user, s.cfg.LockoutAttempts, s.cfg.LockoutMinutes)
		_ = s.userRepo.Update(user)

		isNowLocked, lockedUntilTime := IsLocked(user)
		if isNowLocked {
			remaining := time.Until(lockedUntilTime).Round(time.Second)
			return nil, nil, fmt.Errorf("%w; please try again in %v", ErrAccountLocked, remaining)
		}

		remainingAttempts := s.cfg.LockoutAttempts - user.FailedAttempts
		return nil, nil, fmt.Errorf("%w (%d attempt(s) remaining)", ErrInvalidCredentials, remainingAttempts)
	}

	// Reset failed attempts in-memory and update DB
	ResetFailedAttempts(user)
	if err := s.userRepo.Update(user); err != nil {
		return nil, nil, fmt.Errorf("failed to update user login state: %w", err)
	}

	// If MFA is enabled, return LoginResult requiring OTP verification (No session created yet!)
	if user.MFAEnabled {
		return &LoginResult{
			User:        user,
			MFARequired: true,
		}, nil, nil
	}

	// If MFA is disabled, update LastLogin and create session
	now := time.Now().UTC()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, nil, fmt.Errorf("failed to update last login time: %w", err)
	}

	session, err := CreateSession(s.sessionRepo, user.ID, s.cfg.SessionTimeout)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &LoginResult{
		User:        user,
		MFARequired: false,
	}, session, nil
}

// CompleteMFALogin completes authentication for MFA-enabled accounts upon valid OTP code verification.
func (s *AuthService) CompleteMFALogin(user *models.User, otpCode string) (*models.Session, error) {
	if !user.MFAEnabled {
		return nil, ErrMFANotEnabled
	}

	if !mfa.VerifyOTP(otpCode, user.MFASecret) {
		return nil, ErrInvalidOTP
	}

	now := time.Now().UTC()
	user.LastLogin = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update last login time: %w", err)
	}

	session, err := CreateSession(s.sessionRepo, user.ID, s.cfg.SessionTimeout)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

// EnableMFA generates a new secret and provisioning URL for enabling 2FA.
func (s *AuthService) EnableMFA(userID uint) (string, string, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return "", "", err
	}

	key, err := mfa.GenerateSecret(user.Username)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate TOTP secret: %w", err)
	}

	secret := key.Secret()
	provisioningURL := mfa.GenerateProvisioningURL(key)

	return secret, provisioningURL, nil
}

// ConfirmEnableMFA verifies the OTP code against the secret and persists MFA activation.
func (s *AuthService) ConfirmEnableMFA(userID uint, secret string, otpCode string) error {
	if !mfa.VerifyOTP(otpCode, secret) {
		return ErrInvalidOTP
	}

	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	user.MFAEnabled = true
	user.MFASecret = secret

	return s.userRepo.Update(user)
}

// DisableMFA deactivates 2FA for the user.
func (s *AuthService) DisableMFA(userID uint) error {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return err
	}

	user.MFAEnabled = false
	user.MFASecret = ""

	return s.userRepo.Update(user)
}

// Logout destroys the current session token.
func (s *AuthService) Logout(token string) error {
	return DestroySession(s.sessionRepo, token)
}

// ValidateSession verifies a session token and returns the associated User and Session models.
func (s *AuthService) ValidateSession(token string) (*models.User, *models.Session, error) {
	session, err := ValidateSession(s.sessionRepo, token)
	if err != nil {
		return nil, nil, err
	}

	user, err := s.userRepo.GetByID(session.UserID)
	if err != nil {
		return nil, nil, err
	}

	return user, session, nil
}
