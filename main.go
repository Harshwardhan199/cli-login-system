package main

import (
	"log"

	"cli-login-system/internal/auth"
	"cli-login-system/internal/config"
	"cli-login-system/internal/database"
	"cli-login-system/internal/cli"
	"cli-login-system/internal/repository"
)

func main() {
	// 1. Load configuration from environment / .env file
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// 2. Connect to PostgreSQL database (with retries and AutoMigrate)
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 3. Initialize concrete repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	// 4. Automatically clean up expired sessions on startup
	if err := sessionRepo.DeleteExpired(); err != nil {
		log.Printf("Warning: Failed to clean up expired sessions on startup: %v", err)
	}

	// 5. Initialize Authentication Service
	authService := auth.NewAuthService(userRepo, sessionRepo, cfg)

	// 6. Initialize and start interactive CLI shell
	appCLI := cli.NewCLI(authService)
	if err := appCLI.Start(); err != nil {
		log.Fatalf("CLI application error: %v", err)
	}
}
