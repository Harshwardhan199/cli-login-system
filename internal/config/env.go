package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all environment configurations for the CLI login system.
type Config struct {
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	SessionTimeout  time.Duration
	LockoutAttempts int
	LockoutMinutes  time.Duration
}

// LoadConfig loads environment variables from .env file (if present) and returns a Config struct.
func LoadConfig() (*Config, error) {
	// Attempt to load .env file; ignore error if file does not exist.
	_ = godotenv.Load()

	dbHost := getEnv("DB_HOST", "postgres")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "cli_login_db")

	sessionTimeoutStr := getEnv("SESSION_TIMEOUT", "15m")
	sessionTimeout, err := time.ParseDuration(sessionTimeoutStr)
	if err != nil {
		// Fallback if integer minute value was provided instead of duration string
		if minutes, numErr := strconv.Atoi(sessionTimeoutStr); numErr == nil {
			sessionTimeout = time.Duration(minutes) * time.Minute
		} else {
			sessionTimeout = 15 * time.Minute
		}
	}

	lockoutAttemptsStr := getEnv("LOCKOUT_ATTEMPTS", "3")
	lockoutAttempts, err := strconv.Atoi(lockoutAttemptsStr)
	if err != nil || lockoutAttempts <= 0 {
		lockoutAttempts = 3
	}

	lockoutMinutesStr := getEnv("LOCKOUT_MINUTES", "15")
	lockoutMinutesInt, err := strconv.Atoi(lockoutMinutesStr)
	var lockoutMinutes time.Duration
	if err == nil && lockoutMinutesInt > 0 {
		lockoutMinutes = time.Duration(lockoutMinutesInt) * time.Minute
	} else if duration, parseErr := time.ParseDuration(lockoutMinutesStr); parseErr == nil {
		lockoutMinutes = duration
	} else {
		lockoutMinutes = 15 * time.Minute
	}

	return &Config{
		DBHost:          dbHost,
		DBPort:          dbPort,
		DBUser:          dbUser,
		DBPassword:      dbPassword,
		DBName:          dbName,
		SessionTimeout:  sessionTimeout,
		LockoutAttempts: lockoutAttempts,
		LockoutMinutes:  lockoutMinutes,
	}, nil
}

// getEnv retrieves environment variable by key or returns a fallback value.
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
