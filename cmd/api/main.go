package main

import (
	"fmt"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/redis"
	"restro-pos/internal/eventChannel"
	"restro-pos/internal/modules/admin"
	"restro-pos/internal/modules/auth"
	"restro-pos/internal/modules/outlet"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Starting server...")
	if dbError := db.Init("root:root@tcp(127.0.0.1:3306)/restroPOS?parseTime=true"); dbError != nil {
		panic(dbError)
	}
	defer db.Close()
	if redisError := redis.Init("localhost:6379"); redisError != nil {
		panic(redisError)
	}
	defer redis.Close()
	router := gin.Default()
	router.Static("/uploads", "./uploads")
	auth.Register(router)
	admin.Register(router)
	outlet.Register(router)

	router.GET("/event", eventChannel.HandleEvent)
	events.InitAppEventHub()

	router.Run(":8080")
}
