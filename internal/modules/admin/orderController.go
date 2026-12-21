package admin

import (
	"restro-pos/internal/core/response"

	"github.com/gin-gonic/gin"
)

func listActiveOrders(context *gin.Context) {
	listResponse := ListActiveRestaurantOrders(context.GetString("userId"), context.Query("restaurant_id"))
	if !listResponse.Success {
		response.Error(context, mapAdminErrorStatus(listResponse.StatusCode), listResponse.Message, nil)
		return
	}
	response.Success(context, 200, listResponse.Message, map[string]any{"orderList": listResponse.Data})
}

func updateOrderStatus(context *gin.Context) {
	updateResponse := UpdateRestaurantOrderStatus(
		context.GetString("userId"),
		context.PostForm("order_id"),
		context.PostForm("status"),
		context.PostForm("session_id"),
	)
	if !updateResponse.Success {
		response.Error(context, mapAdminErrorStatus(updateResponse.StatusCode), updateResponse.Message, nil)
		return
	}
	response.Success(context, 200, updateResponse.Message, map[string]any{"order": updateResponse.Data})
}
