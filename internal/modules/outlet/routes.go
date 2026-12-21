package outlet

import (
	"restro-pos/internal/core/auth"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine) {
	outletRoutes := router.Group("/outlet")
	outletRoutes.Use(auth.SessionMiddleware())
	outletRoutes.POST("/session/start", startSession)
	outletRoutes.GET("/session", getSession)
	outletRoutes.POST("/session/pay", paySession)
	outletRoutes.GET("/menu", getMenu)
	outletRoutes.GET("/details", getOuletDetails)
	outletRoutes.GET("/list", listNearbyRestaurant)
	outletRoutes.POST("/order/add", addOrder)
}
