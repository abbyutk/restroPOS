package auth

import (
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func Login(username string, password string) response.Response {
	return response.Response{
		Success: true,
		Message: "Login successful",
		Data:    "token",
	}
}

func RegisterUser(email string, password string, phone string, name string) response.Response {

	//Step 1 :: Check if user exists
	existingUser := repository.GetUserWithEmailOrPhone(email, phone)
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
