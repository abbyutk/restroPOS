package auth

import "github.com/gin-gonic/gin"
import "restro-pos/internal/core/response"
import "log"

func login(context *gin.Context) {
	username := context.PostForm("username")
	password := context.PostForm("password")
	log.Println(username, password)
	if username == "" || password == ""{
		response.Error(context, 400, "Username and password are required")
		return
	}
	loginResponse := Login(username, password)
	if loginResponse.Success == false {
		response.Error(context, 500, loginResponse.Message)
		return
	}
	response.Success(context, 200, loginResponse.Message, loginResponse.Data)
}