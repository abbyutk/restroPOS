package auth


import "restro-pos/internal/core/response"

func Login(username string, password string) response.Response {
	return response.Response{
		Success: true,
		Message: "Login successful",
		Data: "token",
	}
}