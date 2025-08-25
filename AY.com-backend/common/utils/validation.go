package utils

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
)

func ValidateName(name string) (bool, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return false, "Name is required"
	}
	if len(name) < 4 {
		return false, "Name must be at least 4 characters"
	}
	
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsSpace(r) {
			return false, "Name cannot contain symbols or numbers"
		}
	}
	return true, ""
}

func ValidateUsername(username string) (bool, string) {
	if username == "" {
		return false, "Username is required"
	}
	if len(username) < 4 {
		return false, "Username must be at least 4 characters"
	}
	
	match, _ := regexp.MatchString(`^[a-zA-Z0-9_]+$`, username)
	if !match {
		return false, "Username can only contain letters, numbers and underscores"
	}
	return true, ""
}

func ValidateEmail(email string) (bool, string) {
	email = strings.TrimSpace(email)
	if email == "" {
		return false, "Email is required"
	}
	
	match, _ := regexp.MatchString(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`, email)
	if !match {
		return false, "Email format is invalid. Must follow pattern: name@domain.com"
	}
	return true, ""
}

func ValidatePassword(password string) (bool, string) {
	if password == "" {
		return false, "Password is required"
	}
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}
	
	hasUpper := false
	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
			break
		}
	}
	if !hasUpper {
		return false, "Password must contain at least one uppercase letter"
	}
	
	hasLower := false
	for _, char := range password {
		if unicode.IsLower(char) {
			hasLower = true
			break
		}
	}
	if !hasLower {
		return false, "Password must contain at least one lowercase letter"
	}
	
	hasDigit := false
	for _, char := range password {
		if unicode.IsDigit(char) {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		return false, "Password must contain at least one number"
	}
	
	hasSpecial := false
	for _, char := range password {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			hasSpecial = true
			break
		}
	}
	if !hasSpecial {
		return false, "Password must contain at least one special character"
	}
	
	return true, ""
}

func ValidatePasswords(password, confirmPassword string) (bool, string) {
	if password != confirmPassword {
		return false, "Passwords don't match"
	}
	return true, ""
}

func ValidateAge(dateOfBirth time.Time) (bool, string) {
	if dateOfBirth.IsZero() {
		return false, "Date of birth is required"
	}
	
	today := time.Now()
	age := today.Year() - dateOfBirth.Year()
	
	if today.Month() < dateOfBirth.Month() || 
	   (today.Month() == dateOfBirth.Month() && today.Day() < dateOfBirth.Day()) {
		age--
	}
	
	if age < 13 {
		return false, "You must be at least 13 years old to register"
	}
	
	return true, ""
}

func ValidateGender(gender string) (bool, string) {
	if gender == "" {
		return false, "Gender is required"
	}
	
	gender = strings.ToLower(gender)
	validGenders := []string{"male", "female"}
	
	for _, valid := range validGenders {
		if gender == valid {
			return true, ""
		}
	}
	
	return false, fmt.Sprintf("Gender must be one of: %s", strings.Join(validGenders, ", "))
}

func ValidateSecurityQuestion(question, answer string) (bool, string) {
	if question == "" {
		return false, "Security question is required"
	}
	if answer == "" {
		return false, "Security answer is required"
	}
	return true, ""
}
