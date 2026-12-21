package auth

import (
	"net/http"
	"restro-pos/internal/core/config"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetUserIdFromAuthToken(authToken string, userIdKey string) string {
	authClaim := jwt.MapClaims{}

	token, err := jwt.ParseWithClaims(authToken, authClaim, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.JWTSecret), nil
	})

	if err != nil || !token.Valid {
		return ""
	}
	userID, isUserIdExists := authClaim[userIdKey].(string)
	if !isUserIdExists {
		return ""
	}
	return userID
}

func GetAuthHeader(context *gin.Context) *string {
	bearerAuthString := context.GetHeader("Authorization")
	authStringList := strings.Split(bearerAuthString, " ")
	if len(authStringList) < 2 {
		return nil
	}
	return &authStringList[1]
}

func AuthMiddleware() gin.HandlerFunc {
	return func(context *gin.Context) {
		authToken := GetAuthHeader(context)
		if authToken == nil {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header",
			})
		}
		userId := GetUserIdFromAuthToken(*authToken, "UserId")
		if userId == "" {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header",
			})
			return
		}
		context.Set("userId", userId)
		context.Next()
	}
}

func SessionMiddleware() gin.HandlerFunc {
	return func(context *gin.Context) {
		authToken := GetAuthHeader(context)
		if authToken == nil {
			context.Next()
			return
		}
		customerId := GetUserIdFromAuthToken(*authToken, "CustomerId")
		if customerId == "" {
			context.Next()
			return
		}
		context.Set("CustomerId", customerId)
		context.Next()
	}
}
