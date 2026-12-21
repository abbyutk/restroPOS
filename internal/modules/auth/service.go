package auth

import (
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func Login(email string, password string) response.Response {
	//Step 1 :: Fetch user with email
	logger.Info("Step 1 :: ", "Fetching user with email :: ", email)
	user, passwordHash := repository.GetUserByEmailWithPasswordHash(email)
	logger.Info("Step 2 :: ", "Fetched user with password :: ", user)
	if user == nil || passwordHash == "" {
		return response.Response{
			Success: false,
			Message: "Username or password Incorrect.",
		}
	}
	comparePasswordError := ComparePassWordAndHash(password, passwordHash)
	logger.Info("Step 3 :: ", "Compare password error :: ", comparePasswordError)
	if comparePasswordError != nil {
		return response.Response{
			Success: false,
			Message: "Username or password Incorrect.",
		}
	}
	//Step 4 :: Generate token
	userAuthToken := GenerateAdminAuthToken(*user)
	if userAuthToken == "" {
		return response.Response{
			Success: false,
			Message: "Something went wrong...",
		}
	}
	return response.Response{
		Success: true,
		Message: "Login successful",
		Data:    map[string]string{"token": userAuthToken},
	}
}

func RegisterUser(email string, password string, phone string, name string) response.Response {

	//Step 1 :: Check if user exists
	existingUser := repository.GetUserByEmailAndPhone(email, phone)
	if existingUser != nil {
		return response.Response{
			Success: false,
			Message: "User already exists with this email or phone",
		}
	}

	//Step 2 :: Hash password
	passwordHash, err := HashPassword(password)

	if err != nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to hash password",
			StatusCode: "ERR_HASH",
		}
	}

	//Step 3 :: Create user with te provided details
	_, isUserCreated := repository.CreateUser(email, phone, passwordHash, name)

	if isUserCreated == false {
		return response.Response{
			Success:    false,
			Message:    "Unable to create user",
			StatusCode: "ERR_USER_SQL",
		}
	}

	return response.Response{
		Success: true,
		Message: "User created successfully!!",
	}
}
