package response

import (
	"github.com/gin-gonic/gin"
)

type Response struct {
	Data       any    `json:"data"`
	Success    bool   `json:"success"`
	Message    string `json:"message"`
	StatusCode string `json:"status_code"`
}

func Success(context *gin.Context, status int, message string, data interface{}) {
	context.JSON(status, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(context *gin.Context, status int, message string, data interface{}) {
	context.JSON(status, Response{
		Success: false,
		Message: message,
		Data:    data,
	})
}
