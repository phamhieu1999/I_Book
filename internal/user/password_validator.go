package user

import (
	"strings"
	"unicode"

	"project1/internal/apperr"
)

// ValidatePasswordStrength checks password strength requirements
func ValidatePasswordStrength(password string) error {
	if len(password) < 8 {
		return apperr.New(apperr.CodeInvalidInput, "password must be at least 8 characters")
	}

	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	var missing []string
	if !hasUpper {
		missing = append(missing, "uppercase letter")
	}
	if !hasLower {
		missing = append(missing, "lowercase letter")
	}
	if !hasNumber {
		missing = append(missing, "number")
	}
	if !hasSpecial {
		missing = append(missing, "special character")
	}

	if len(missing) > 0 {
		return apperr.New(apperr.CodeInvalidInput, "password must contain at least one: "+strings.Join(missing, ", "))
	}

	return nil
}

