package auth

import "github.com/gin-gonic/gin"

func Register(router *gin.Engine) {
	router.POST("/auth/login", login)
	router.POST("/auth/register", register)
	customerRoute := router.Group("/auth/customer")
	customerRoute.POST("/login", customerLogin)
	customerRoute.POST("/verify", verifyCustomerOTP)
}
