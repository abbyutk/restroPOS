package outlet

import (
	"restro-pos/internal/core/jobWorker"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/response"
	"time"

	stdctx "context"

	"github.com/gin-gonic/gin"
)

func startSession(context *gin.Context) {
	qrToken := context.PostForm("qr_token")
	customerId := context.GetString("CustomerId")

	waitContext, cancel := stdctx.WithTimeout(context.Request.Context(), 10*time.Second)
	defer cancel()

	startResponse := jobWorker.Submit(waitContext, func(jobContext stdctx.Context) response.Response {
		logger.Info("job started")
		time.Sleep(8 * time.Second)
		result := StartSession(qrToken, customerId)
		logger.Info("job finished")
		return result
	})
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

func getOuletDetails(context *gin.Context) {
	outletId := context.Query("outlet_id")
	if outletId == "" {
		response.Error(context, 400, "outlet_id is required.", nil)
		return
	}
	outletDetails := getOutletDetails(outletId)
	if outletDetails == nil {
		response.Error(context, 404, "Outlet details not found.", nil)
		return
	}

	response.Success(context, 200, "Outlet details fetched successfully.", map[string]any{"outletDetails": outletDetails})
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
		context.GetString("CustomerId"),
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

func listNearbyRestaurant(context *gin.Context) {
	lat := context.Query("lat")
	lng := context.Query("lng")

	if lat == "" || lng == "" {
		response.Error(context, 400, "Lat and lng are required.", map[string]any{"lat": lat, "lng": lng})
		return
	}

	outletList := ListNearbyRestaurant(lat, lng)
	response.Success(context, 200, "Restaurants fetched successfully.", map[string]any{"outletList": outletList})
}
