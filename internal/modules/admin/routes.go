package admin

import (
	"restro-pos/internal/core/auth"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine) {
	//Route groups
	restroRoutes := router.Group("/restro")

	//Protected groups
	restroRoutes.Use(auth.AuthMiddleware())

	//Route defination
	restroRoutes.POST("/add", addRestaurant)
	restroRoutes.GET("/list", listRestaurants)
	restroRoutes.POST("/category/add", addCategory)
	restroRoutes.GET("/categories", listCategories)
	restroRoutes.POST("/dish/add", addDish)
	restroRoutes.POST("/dish/update", updateDish)
	restroRoutes.GET("/dishes", listDishes)
	restroRoutes.POST("/table/add", addTable)
	restroRoutes.POST("/table/update", updateTable)
	restroRoutes.GET("/tables", listTables)
	restroRoutes.GET("/sessions", listSessions)
	restroRoutes.GET("/session/detail", getSessionDetail)
	restroRoutes.POST("/session/close", closeSession)
	restroRoutes.GET("/orders/active", listActiveOrders)
	restroRoutes.POST("/order/status", updateOrderStatus)
}
