package auth

import (
	"restro-pos/internal/core/response"

	"github.com/gin-gonic/gin"
)

func login(context *gin.Context) {
	email := context.PostForm("email")
	password := context.PostForm("password")
	if email == "" || password == "" {
		response.Error(context, 400, "Username and password are required", nil)
		return
	}
	loginResponse := Login(email, password)
	if loginResponse.Success == false {
		response.Error(context, 500, loginResponse.Message, nil)
		return
	}
	response.Success(context, 200, loginResponse.Message, loginResponse.Data)
}

func register(context *gin.Context) {
	name := context.PostForm("name")
	password := context.PostForm("password")
	email := context.PostForm("email")
	phone := context.PostForm("phone")
	errorList := ValidateSignUpData(name, password, email, phone)

	if len(errorList) > 0 {
		response.Error(context, 400, "All fields are mandatory", gin.H{"errorList": errorList})
		return
	}
	loginResponse := RegisterUser(email, password, phone, name)
	if loginResponse.Success == false {
		response.Error(context, 500, loginResponse.Message, nil)
		return
	}
	response.Success(context, 200, loginResponse.Message, loginResponse.Data)
}
