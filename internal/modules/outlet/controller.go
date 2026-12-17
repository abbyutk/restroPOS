package outlet

import (
	"restro-pos/internal/core/response"

	"github.com/gin-gonic/gin"
)

func startSession(context *gin.Context) {
	startResponse := StartSession(context.PostForm("qr_token"))
	if !startResponse.Success {
		response.Error(context, 400, startResponse.Message, nil)
		return
	}
	response.Success(context, 200, startResponse.Message, map[string]any{"session": startResponse.Data})
}

func getSession(context *gin.Context) {
	sessionResponse := GetSessionDetails(context.Query("session_id"))
	if !sessionResponse.Success {
		response.Error(context, 400, sessionResponse.Message, nil)
		return
	}
	response.Success(context, 200, sessionResponse.Message, sessionResponse.Data)
}

func getMenu(context *gin.Context) {
	menuResponse := GetMenuByQrToken(context.Query("qr_token"))
	if !menuResponse.Success {
		response.Error(context, 400, menuResponse.Message, nil)
		return
	}
	response.Success(context, 200, menuResponse.Message, map[string]any{"dishList": menuResponse.Data})
}

func addOrder(context *gin.Context) {
	addOrderResponse := AddOrder(
		context.PostForm("session_id"),
		context.PostForm("items"),
		context.PostForm("notes"),
	)
	if !addOrderResponse.Success {
		response.Error(context, 400, addOrderResponse.Message, nil)
		return
	}
	response.Success(context, 200, addOrderResponse.Message, map[string]any{"order": addOrderResponse.Data})
}

func paySession(context *gin.Context) {
	payResponse := PaySession(context.PostForm("session_id"))
	if !payResponse.Success {
		response.Error(context, 400, payResponse.Message, nil)
		return
	}
	response.Success(context, 200, payResponse.Message, map[string]any{"session": payResponse.Data})
}
