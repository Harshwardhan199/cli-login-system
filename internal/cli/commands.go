package cli

import (
	"fmt"
	"time"

	"cli-login-system/internal/auth"
	"cli-login-system/internal/models"
)

// CLI struct holds references to dependencies and active user session state.
type CLI struct {
	authService    *auth.AuthService
	currentUser    *models.User
	currentSession *models.Session
}

// NewCLI constructs a CLI instance with the AuthService dependency.
func NewCLI(authService *auth.AuthService) *CLI {
	return &CLI{
		authService: authService,
	}
}

// DisplayUserDetails prints a clean summary of user details immediately following successful authentication.
func (c *CLI) DisplayUserDetails(user *models.User, session *models.Session) {
	fmt.Println("\n==========================================")
	fmt.Println("         SUCCESSFUL LOGIN DETAILS         ")
	fmt.Println("==========================================")
	fmt.Printf(" Username:           %s\n", user.Username)
	fmt.Printf(" Registration Date:  %s\n", user.CreatedAt.Format("2006-01-02 15:04:05 MST"))

	mfaStatus := "Disabled"
	if user.MFAEnabled {
		mfaStatus = "Enabled"
	}
	fmt.Printf(" MFA Status:         %s\n", mfaStatus)

	lastLoginStr := "First login"
	if user.LastLogin != nil {
		lastLoginStr = user.LastLogin.Format("2006-01-02 15:04:05 MST")
	}
	fmt.Printf(" Last Login:         %s\n", lastLoginStr)

	if session != nil {
		fmt.Printf(" Session Expiration: %s\n", session.ExpiresAt.Format("2006-01-02 15:04:05 MST"))
	}
	fmt.Println("==========================================\n")
}

// DisplayWhoAmI prints details for the currently active session including remaining time.
func (c *CLI) DisplayWhoAmI() {
	if c.currentUser == nil || c.currentSession == nil {
		fmt.Println("[Error] No active session. Please log in.")
		return
	}

	now := time.Now().UTC()
	remaining := time.Duration(0)
	if c.currentSession.ExpiresAt.After(now) {
		remaining = c.currentSession.ExpiresAt.Sub(now).Round(time.Second)
	}

	fmt.Println("\n==========================================")
	fmt.Println("          CURRENT USER SESSION            ")
	fmt.Println("==========================================")
	fmt.Printf(" Username:               %s\n", c.currentUser.Username)
	fmt.Printf(" Registration Date:      %s\n", c.currentUser.CreatedAt.Format("2006-01-02 15:04:05 MST"))

	mfaStatus := "Disabled"
	if c.currentUser.MFAEnabled {
		mfaStatus = "Enabled"
	}
	fmt.Printf(" MFA Status:             %s\n", mfaStatus)

	lastLoginStr := "First login"
	if c.currentUser.LastLogin != nil {
		lastLoginStr = c.currentUser.LastLogin.Format("2006-01-02 15:04:05 MST")
	}
	fmt.Printf(" Last Login:             %s\n", lastLoginStr)
	fmt.Printf(" Session Expiration:     %s\n", c.currentSession.ExpiresAt.Format("2006-01-02 15:04:05 MST"))
	fmt.Printf(" Remaining Session Time: %v\n", remaining)
	fmt.Println("==========================================\n")
}

// DisplayHelp displays available commands depending on authentication state.
func (c *CLI) DisplayHelp() {
	fmt.Println("\nAvailable Commands:")
	if c.currentUser == nil {
		fmt.Println("  register  - Register a new account")
		fmt.Println("  login     - Log into an existing account")
		fmt.Println("  clear     - Clear terminal screen")
		fmt.Println("  help      - Display this help message")
		fmt.Println("  exit      - Exit the application")
	} else {
		fmt.Println("  whoami     - Display active session user details")
		fmt.Println("  enable-2fa - Enable TOTP Multi-Factor Authentication")
		fmt.Println("  disable-2fa- Disable TOTP Multi-Factor Authentication")
		fmt.Println("  logout     - Log out of current session")
		fmt.Println("  clear      - Clear terminal screen")
		fmt.Println("  help       - Display this help message")
		fmt.Println("  exit       - Exit the application")
	}
	fmt.Println()
}

// validateCurrentSession ensures session is valid before performing authenticated actions.
func (c *CLI) validateCurrentSession() bool {
	if c.currentSession == nil {
		c.currentUser = nil
		return false
	}

	user, session, err := c.authService.ValidateSession(c.currentSession.Token)
	if err != nil {
		fmt.Printf("[Session Error] %v. Logging out...\n", err)
		c.currentUser = nil
		c.currentSession = nil
		return false
	}

	c.currentUser = user
	c.currentSession = session
	return true
}
