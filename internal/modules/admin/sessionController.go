package admin

import (
	"restro-pos/internal/core/response"

	"github.com/gin-gonic/gin"
)

func mapAdminErrorStatus(statusCode string) int {
	switch statusCode {
	case "ERR_UNAUTHORIZED":
		return 401
	case "ERR_FORBIDDEN":
		return 403
	default:
		return 400
	}
}

func listSessions(context *gin.Context) {
	listResponse := ListRestaurantSessions(
		context.GetString("userId"),
		context.Query("restaurant_id"),
		context.Query("status"),
	)
	if !listResponse.Success {
		response.Error(context, mapAdminErrorStatus(listResponse.StatusCode), listResponse.Message, nil)
		return
	}
	response.Success(context, 200, listResponse.Message, map[string]any{"sessionList": listResponse.Data})
}

func getSessionDetail(context *gin.Context) {
	detailResponse := GetRestaurantSessionDetail(context.GetString("userId"), context.Query("session_id"))
	if !detailResponse.Success {
		response.Error(context, mapAdminErrorStatus(detailResponse.StatusCode), detailResponse.Message, nil)
		return
	}
	response.Success(context, 200, detailResponse.Message, detailResponse.Data)
}

func closeSession(context *gin.Context) {
	closeResponse := CloseRestaurantSession(context.GetString("userId"), context.PostForm("session_id"))
	if !closeResponse.Success {
		response.Error(context, mapAdminErrorStatus(closeResponse.StatusCode), closeResponse.Message, nil)
		return
	}
	response.Success(context, 200, closeResponse.Message, map[string]any{"session": closeResponse.Data})
}
