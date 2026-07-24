# CLI Login System in Go

A command-line authentication system written in idiomatic Go following clean separation of concerns and modular package architecture. The application supports user registration, bcrypt password hashing, account lockout mechanisms, database-backed sessions using UUID tokens, Google Authenticator-compatible TOTP Multi-Factor Authentication (MFA), an interactive shell using `readline`, PostgreSQL data storage with GORM AutoMigrate, and Docker Compose deployment.

## Architecture Overview

CLI Shell (readline)
│
▼
Auth Service (Orchestrator)
│
├── Password Policy & Bcrypt
├── Account Lockout Logic (Pure In-Memory)
├── Session Expiration & UUID Token Manager
└── TOTP MFA Generator & Validator (Pure)
│
▼
Repositories (UserRepository, SessionRepository - Concrete GORM)
│
▼
PostgreSQL Database

## Folder Structure

cli-login-system/
│
├── internal/
│ ├── auth/
│ │ ├── lockout.go # Account lockout business logic (pure in-memory)
│ │ ├── password.go # Password complexity validation & bcrypt hashing
│ │ ├── service.go # High-level AuthService orchestrator & LoginResult struct
│ │ └── session.go # Session creation, validation, and expiration deletion
│ ├── cli/
│ │ ├── commands.go # CLI handlers and user detail displays
│ │ └── prompt.go # Readline interactive shell & tab autocompleter
│ ├── config/
│ │ └── env.go # Environment configuration loader (.env parser)
│ ├── database/
│ │ └── db.go # PostgreSQL connection manager with retries & AutoMigrate
│ ├── mfa/
│ │ └── totp.go # Pure Google Authenticator TOTP generator & validator
│ ├── models/
│ │ ├── session.go # GORM Session database model
│ │ └── user.go # GORM User database model
│ └── repository/
│ ├── session_repository.go # Concrete GORM SessionRepository
│ └── user_repository.go # Concrete GORM UserRepository
│
├── migrations/
│   ├── 001_create_users.sql    # DDL Migration file for users table schema
│   └── 002_create_sessions.sql # DDL Migration file for sessions table schema
├── .env # Environment variables configuration file
├── .gitignore # Git ignore configuration
├── Dockerfile # Multi-stage Docker build configuration
├── docker-compose.yml # Docker Compose orchestration file
├── go.mod # Go module definition
├── go.sum # Go module checksums
├── main.go # Application main entrypoint
└── README.md # Complete project documentation

## Database Schema

The database schema is managed dynamically during startup via GORM `AutoMigrate()`.

### 1. `users` Table

| Column            | Type          | Constraints          | Description                              |
| :---------------- | :------------ | :------------------- | :--------------------------------------- |
| `id`              | `bigserial`   | `PRIMARY KEY`        | Unique User ID                           |
| `username`        | `varchar`     | `UNIQUE`, `NOT NULL` | User login handle                        |
| `password_hash`   | `text`        | `NOT NULL`           | Bcrypt hashed password                   |
| `created_at`      | `timestamptz` | `NOT NULL`           | Account registration UTC timestamp       |
| `last_login`      | `timestamptz` | `NULL`               | Last successful login UTC timestamp      |
| `mfa_enabled`     | `boolean`     | `DEFAULT false`      | MFA status flag                          |
| `mfa_secret`      | `text`        | `NULL`               | Base32 encoded TOTP secret key           |
| `failed_attempts` | `integer`     | `DEFAULT 0`          | Consecutive failed login attempt count   |
| `locked_until`    | `timestamptz` | `NULL`               | Account lockout expiration UTC timestamp |

### 2. `sessions` Table

| Column       | Type          | Constraints                                  | Description                      |
| :----------- | :------------ | :------------------------------------------- | :------------------------------- |
| `id`         | `bigserial`   | `PRIMARY KEY`                                | Unique Session ID                |
| `user_id`    | `bigint`      | `NOT NULL`, `FOREIGN KEY (users.id) CASCADE` | Associated User ID               |
| `token`      | `varchar`     | `UNIQUE`, `NOT NULL`                         | UUID v4 Session Token            |
| `created_at` | `timestamptz` | `NOT NULL`                                   | Session creation UTC timestamp   |
| `expires_at` | `timestamptz` | `NOT NULL`, `INDEX`                          | Session expiration UTC timestamp |

## Setup & Running Instructions

### Docker Compose Execution (Recommended)

Since this is an interactive CLI application, launch it interactively using Docker Compose.

#### First Run

Build the application image, start PostgreSQL, and launch the interactive CLI:

```bash
docker-compose run --rm --build app
```

#### Subsequent Runs

Launch the interactive CLI without rebuilding the image:

```bash
docker-compose run --rm app
```

Alternatively, start the services in the background and attach to the CLI container:

```bash
docker-compose up -d
docker attach cli_login_app
```

## Available CLI Commands

| Command       | Allowed Auth State          | Description                                                                     |
| :------------ | :-------------------------- | :------------------------------------------------------------------------------ |
| `register`    | Unauthenticated (`>`)       | Register a new user with password policy validation                             |
| `login`       | Unauthenticated (`>`)       | Authenticate user and initiate session (prompts for OTP if MFA enabled)         |
| `whoami`      | Authenticated (`username>`) | Display user details, registration date, MFA status, and remaining session time |
| `enable-2fa`  | Authenticated (`username>`) | Generate TOTP key and enable Google Authenticator 2FA                           |
| `disable-2fa` | Authenticated (`username>`) | Deactivate TOTP Multi-Factor Authentication                                     |
| `logout`      | Authenticated (`username>`) | Destroy active session token and reset prompt                                   |
| `clear`       | Any State                   | Clear the terminal screen                                                       |
| `help`        | Any State                   | Print context-sensitive command help                                            |
| `exit`        | Any State                   | Terminate application cleanly                                                   |

## Example CLI Session

```
==========================================
      WELCOME TO CLI LOGIN SYSTEM
Type 'help' to view available commands.
==========================================
> register
Enter Username: alice
Enter Password: [masked: Password1]
[Success] User 'alice' registered successfully! You can now log in.

> login
Enter Username: alice
Enter Password: [masked: Password1]

==========================================
         SUCCESSFUL LOGIN DETAILS
==========================================
 Username:           alice
 Registration Date:  2026-07-23 21:00:00 UTC
 MFA Status:         Disabled
 Last Login:         First login
 Session Expiration: 2026-07-23 21:15:00 UTC
==========================================

alice> whoami

==========================================
          CURRENT USER SESSION
==========================================
 Username:               alice
 Registration Date:      2026-07-23 21:00:00 UTC
 MFA Status:             Disabled
 Last Login:             First login
 Session Expiration:     2026-07-23 21:15:00 UTC
 Remaining Session Time: 14m52s
==========================================

alice> enable-2fa

==========================================
     ENABLE MULTI-FACTOR AUTHENTICATION
==========================================
 Secret Key:       JBSWY3DPEHPK3PXP
 Provisioning URL: otpauth://totp/CLILoginSystem:alice?secret=JBSWY3DPEHPK3PXP&issuer=CLILoginSystem
------------------------------------------
Scan the URL or enter Secret Key into Google Authenticator.
==========================================

Enter OTP code from Google Authenticator to confirm: 123456
[Success] Multi-Factor Authentication enabled successfully!

alice> logout
[Success] Logged out successfully.

> login
Enter Username: alice
Enter Password: [masked: Password1]
[MFA Required] Multi-Factor Authentication is enabled for this account.
Enter OTP Passcode: 654321

==========================================
         SUCCESSFUL LOGIN DETAILS
==========================================
 Username:           alice
 Registration Date:  2026-07-23 21:00:00 UTC
 MFA Status:         Enabled
 Last Login:         2026-07-23 21:05:00 UTC
 Session Expiration: 2026-07-23 21:20:00 UTC
==========================================

alice> exit
Exiting CLI application. Goodbye!
```

## Security Features

1. **Password Policy Enforcement**: Validates minimum 8 characters, at least 1 uppercase letter, 1 lowercase letter, and 1 numeric digit (`Password1` is valid; special characters optional).
2. **Bcrypt Password Hashing**: Hashed securely with default cost factor prior to DB storage.
3. **Account Lockout Policy**: Locks out accounts after `LOCKOUT_ATTEMPTS` failed attempts for `LOCKOUT_MINUTES` duration.
4. **Strict MFA Session Isolation**: Sessions are **never created** until all authentication steps (password + OTP) are successfully completed.
5. **Database-backed UUID Sessions**: Random UUID v4 tokens with strict UTC expiration timestamps.
6. **Automatic Session Expire Cleanup**: Expired sessions (`ExpiresAt < time.Now().UTC()`) are automatically deleted on application startup, on login session creation, and upon session validation access.
7. **Masked Password Entry**: `readline` masks password input in terminal.
