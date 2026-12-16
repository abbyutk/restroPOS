package auth

import (
	"net/http"
	"restro-pos/internal/core/config"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetUserIdFromAuthToken(authToken string) string {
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
	userID, isUserIdExists := authClaim["UserId"].(string)
	if !isUserIdExists {
		return ""
	}
	return userID
}

func AuthMiddleware() gin.HandlerFunc {
	return func(context *gin.Context) {
		bearerAuthString := context.GetHeader("Authorization")
		authStringList := strings.Split(bearerAuthString, " ")
		if len(authStringList) < 2 {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization header",
			})
			return
		}
		userId := GetUserIdFromAuthToken(authStringList[1])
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
