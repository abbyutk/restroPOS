package auth

import "github.com/gin-gonic/gin"

func Register(router *gin.Engine) {
	router.POST("/auth/login", login)
	router.POST("/auth/register", register)
}
