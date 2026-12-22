package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/jobWorker"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/redis"
	"restro-pos/internal/eventChannel"
	"restro-pos/internal/modules/admin"
	"restro-pos/internal/modules/auth"
	"restro-pos/internal/modules/outlet"
	"syscall"
	"time"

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
	events.InitAppEventHub()

	jobWorkerInitError := jobWorker.Init(3, 10)

	if jobWorkerInitError != nil {
		panic(jobWorkerInitError)
	}

	defer jobWorker.Shutdown()

	router := gin.Default()
	router.Static("/uploads", "./uploads")
	auth.Register(router)
	admin.Register(router)
	outlet.Register(router)

	router.GET("/event", eventChannel.HandleEvent)

	server := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if serverError := server.ListenAndServe(); serverError != nil && !errors.Is(serverError, http.ErrServerClosed) {
			logger.Error("HTTP server failed", "error", serverError)
			stop()
		}
	}()

	<-signalContext.Done()

	shutdownContext, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if shutdownError := server.Shutdown(shutdownContext); shutdownError != nil {
		logger.Error("HTTP server forced shutdown", "error", shutdownError)
	}
	jobWorker.Shutdown()
}
