package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/chzyer/readline"
)

// DynamicCompleter adapts autocompletion candidates dynamically based on authentication state.
type DynamicCompleter struct {
	cli *CLI
}

func (d *DynamicCompleter) Do(line []rune, pos int) (newLine [][]rune, offset int) {
	var candidates []string
	if d.cli.currentUser == nil {
		candidates = []string{"register", "login", "clear", "help", "exit"}
	} else {
		candidates = []string{"whoami", "enable-2fa", "disable-2fa", "logout", "clear", "help", "exit"}
	}

	prefix := string(line[:pos])
	var matches [][]rune
	for _, c := range candidates {
		if strings.HasPrefix(c, prefix) {
			matches = append(matches, []rune(c[len(prefix):]))
		}
	}

	return matches, len(prefix)
}

// Start launches the interactive readline shell.
func (c *CLI) Start() error {
	completer := &DynamicCompleter{cli: c}

	config := &readline.Config{
		Prompt:          "> ",
		HistoryFile:     ".cli_history",
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	}

	rl, err := readline.NewEx(config)
	if err != nil {
		return fmt.Errorf("failed to initialize readline: %w", err)
	}
	defer rl.Close()

	fmt.Println("==========================================")
	fmt.Println("      WELCOME TO CLI LOGIN SYSTEM         ")
	fmt.Println("Type 'help' to view available commands.   ")
	fmt.Println("==========================================")

	for {
		// Update prompt according to login status
		if c.currentUser == nil {
			rl.SetPrompt("> ")
		} else {
			rl.SetPrompt(fmt.Sprintf("%s> ", c.currentUser.Username))
		}

		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				fmt.Println("\n[Info] Interrupted. Type 'exit' to quit.")
				continue
			} else {
				continue
			}
		} else if err == io.EOF {
			fmt.Println("\nExiting CLI application. Goodbye!")
			break
		} else if err != nil {
			fmt.Printf("[Error] %v\n", err)
			continue
		}

		command := strings.TrimSpace(line)
		if command == "" {
			continue
		}

		switch command {
		case "exit":
			fmt.Println("Exiting CLI application. Goodbye!")
			return nil

		case "clear":
			fmt.Print("\033[H\033[2J")

		case "help":
			c.DisplayHelp()

		case "register":
			if c.currentUser != nil {
				fmt.Println("[Error] You are already logged in. Please log out first.")
				continue
			}
			c.handleRegister(rl)

		case "login":
			if c.currentUser != nil {
				fmt.Println("[Error] You are already logged in. Please log out first.")
				continue
			}
			c.handleLogin(rl)

		case "whoami":
			if !c.validateCurrentSession() {
				continue
			}
			c.DisplayWhoAmI()

		case "enable-2fa":
			if !c.validateCurrentSession() {
				continue
			}
			c.handleEnable2FA(rl)

		case "disable-2fa":
			if !c.validateCurrentSession() {
				continue
			}
			c.handleDisable2FA()

		case "logout":
			if c.currentUser == nil {
				fmt.Println("[Error] No active session.")
				continue
			}
			c.handleLogout()

		default:
			fmt.Printf("[Error] Unknown command: '%s'. Type 'help' for available commands.\n", command)
		}
	}

	return nil
}

func (c *CLI) readLine(rl *readline.Instance, prompt string) (string, error) {
	oldPrompt := rl.Config.Prompt

	rl.SetPrompt(prompt)
	defer rl.SetPrompt(oldPrompt)

	line, err := rl.Readline()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func (c *CLI) readPassword(rl *readline.Instance, prompt string) (string, error) {
	password, err := rl.ReadPassword(prompt)
	if err != nil {
		return "", err
	}

	return string(password), nil
}

func (c *CLI) handleRegister(rl *readline.Instance) {
	username, err := c.readLine(rl, "Username: ")
	if err != nil {
		fmt.Println("[Error] Registration cancelled.")
		return
	}

	if username == "" {
		fmt.Println("[Error] Username cannot be empty.")
		return
	}

	password, err := c.readPassword(rl, "Password: ")
	if err != nil {
		fmt.Println("[Error] Failed to read password.")
		return
	}

	user, err := c.authService.Register(username, password)
	if err != nil {
		fmt.Printf("[Error] Registration failed: %v\n", err)
		return
	}

	fmt.Printf("[Success] User '%s' registered successfully! You can now log in.\n", user.Username)
}

func (c *CLI) handleLogin(rl *readline.Instance) {
	username, err := c.readLine(rl, "Username: ")
	if err != nil {
		fmt.Println("[Error] Login cancelled.")
		return
	}

	if username == "" {
		fmt.Println("[Error] Username cannot be empty.")
		return
	}

	password, err := c.readPassword(rl, "Password: ")
	if err != nil {
		fmt.Println("[Error] Failed to read password.")
		return
	}

	result, session, err := c.authService.Login(username, password)
	if err != nil {
		fmt.Printf("[Error] Login failed: %v\n", err)
		return
	}

	if result.MFARequired {
		fmt.Println("[MFA Required] Multi-Factor Authentication is enabled.")

		otpCode, err := c.readLine(rl, "OTP: ")
		if err != nil {
			fmt.Println("[Error] MFA verification cancelled.")
			return
		}

		session, err = c.authService.CompleteMFALogin(result.User, otpCode)
		if err != nil {
			fmt.Printf("[Error] MFA verification failed: %v\n", err)
			return
		}
	}

	c.currentUser = result.User
	c.currentSession = session

	c.DisplayUserDetails(result.User, session)
}

func (c *CLI) handleEnable2FA(rl *readline.Instance) {
	if c.currentUser.MFAEnabled {
		fmt.Println("[Info] Multi-Factor Authentication is already enabled on your account.")
		return
	}

	secret, provisioningURL, err := c.authService.EnableMFA(c.currentUser.ID)
	if err != nil {
		fmt.Printf("[Error] Failed to initiate 2FA setup: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Println("==========================================")
	fmt.Println("     ENABLE MULTI-FACTOR AUTHENTICATION   ")
	fmt.Println("==========================================")
	fmt.Printf("Secret Key      : %s\n", secret)
	fmt.Printf("Provisioning URL: %s\n", provisioningURL)
	fmt.Println("------------------------------------------")
	fmt.Println("1. Open Google Authenticator.")
	fmt.Println("2. Add a new account.")
	fmt.Println("3. Scan the provisioning URL (or enter the secret manually).")
	fmt.Println("4. Enter the generated OTP below.")
	fmt.Println("==========================================")
	fmt.Println()

	otpCode, err := c.readLine(rl, "OTP: ")
	if err != nil {
		fmt.Println("[Error] 2FA confirmation cancelled.")
		return
	}

	if otpCode == "" {
		fmt.Println("[Error] OTP cannot be empty.")
		return
	}

	if err := c.authService.ConfirmEnableMFA(c.currentUser.ID, secret, otpCode); err != nil {
		fmt.Printf("[Error] Failed to enable 2FA: %v\n", err)
		return
	}

	c.currentUser.MFAEnabled = true

	fmt.Println("[Success] Multi-Factor Authentication enabled successfully!")
}

func (c *CLI) handleDisable2FA() {
	if !c.currentUser.MFAEnabled {
		fmt.Println("[Info] Multi-Factor Authentication is not enabled.")
		return
	}

	if err := c.authService.DisableMFA(c.currentUser.ID); err != nil {
		fmt.Printf("[Error] Failed to disable 2FA: %v\n", err)
		return
	}

	c.currentUser.MFAEnabled = false
	fmt.Println("[Success] Multi-Factor Authentication disabled successfully.")
}

func (c *CLI) handleLogout() {
	if c.currentSession != nil {
		_ = c.authService.Logout(c.currentSession.Token)
	}

	c.currentUser = nil
	c.currentSession = nil
	fmt.Println("[Success] Logged out successfully.")
}
