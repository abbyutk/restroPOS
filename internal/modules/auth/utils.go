package auth

import (
	"golang.org/x/crypto/bcrypt"
)

func ValidateSignUpData(
	name string,
	password string,
	phone string,
	email string,
) []string {
	errorList := []string{}

	if len(name) < 3 || name == "" {
		errorList = append(errorList, "Name is required and must be min of 3 chars.")
	}
	if len(phone) < 5 || phone == "" {
		errorList = append(errorList, "Phone is required and must be min of 5 digit.")
	}
	if len(password) < 8 || password == "" {
		errorList = append(errorList, "Password is required and must be min of 8 chars.")
	}
	if len(email) < 8 || email == "" {
		errorList = append(errorList, "Email is required and must be min of 8 chars.")
	}

	return errorList
}

func ValidateLoginRequestData(email string, password string) (string, bool) {

	if email == "" || password == "" {
		return "Email and Password are mandatory!!", false
	}
	return "", true
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return "", err
	}

	return string(hash), nil
}
