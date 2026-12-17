package outlet

import "github.com/gin-gonic/gin"

func Register(router *gin.Engine) {
	outletRoutes := router.Group("/outlet")
	outletRoutes.POST("/session/start", startSession)
	outletRoutes.GET("/session", getSession)
	outletRoutes.POST("/session/pay", paySession)
	outletRoutes.GET("/menu", getMenu)
	outletRoutes.POST("/order/add", addOrder)
}
