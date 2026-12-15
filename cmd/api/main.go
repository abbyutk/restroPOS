package main

import (
	"fmt"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/redis"
	"restro-pos/internal/modules/auth"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Starting server...")
	if dbError := db.Init("postgresql://postgres:JErumKtggvH0sF9HBJvsuGQF@order-pos-musk-range-pooler.cedar.cloud.layerbase.dev/order_pos?sslmode=require"); dbError != nil {
		panic(dbError)
	}
	defer db.Close()
	if redisError := redis.Init("localhost:6379"); redisError != nil {
		panic(redisError)
	}
	defer redis.Close()
	router := gin.Default()
	auth.Register(router)
	router.Run(":8080")
}
