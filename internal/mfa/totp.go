package mfa

import (
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

// GenerateSecret creates a new TOTP secret key for Google Authenticator compatibility.
func GenerateSecret(username string) (*otp.Key, error) {
	return totp.Generate(totp.GenerateOpts{
		Issuer:      "CLILoginSystem",
		AccountName: username,
	})
}

// GenerateProvisioningURL extracts the QR code OTPAuth provisioning URL from a Key.
func GenerateProvisioningURL(key *otp.Key) string {
	if key == nil {
		return ""
	}
	return key.URL()
}

// VerifyOTP validates a TOTP passcode against the specified secret string.
func VerifyOTP(passcode string, secret string) bool {
	if passcode == "" || secret == "" {
		return false
	}
	return totp.Validate(passcode, secret)
}
