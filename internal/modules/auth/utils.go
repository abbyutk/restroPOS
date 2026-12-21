package auth

import (
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"time"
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

func ComparePassWordAndHash(password string, passwordHash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))

	if err != nil {
		return err
	}

	return nil
}

func GenerateAdminAuthToken(user models.User) string {

	currentTime := time.Now().UTC()

	authClaim := jwt.MapClaims{
		"UserId": user.UserId,
		"exp":    currentTime.Add(1 * time.Hour).UTC().Unix(),
		"iat":    currentTime.UTC().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, authClaim)

	tokenString, err := token.SignedString([]byte(config.JWTSecret))

	if err != nil {
		logger.Error("Auth-UTILS :: GeneraGenerateAdminAuthTokenteAuthToken :: Caught errro :: ", err)
		return ""
	}
	return tokenString
}

func GenerateCustomerAuthToken(customer models.Customer) string {

	currentTime := time.Now().UTC()

	authClaim := jwt.MapClaims{
		"UserId": customer.Id,
		"exp":    currentTime.Add(1 * time.Hour).UTC().Unix(),
		"iat":    currentTime.UTC().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, authClaim)

	tokenString, err := token.SignedString([]byte(config.CustomerJWTSecret))

	if err != nil {
		logger.Error("Auth-UTILS :: GenerateCustomerAuthToken :: Caught errro :: ", err)
		return ""
	}
	return tokenString
}
