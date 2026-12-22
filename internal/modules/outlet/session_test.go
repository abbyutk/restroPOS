package outlet

import (
	"fmt"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/redis"
	"sync"
	"testing"
)

func TestConcurrentOpenSession(t *testing.T) {
	const totalRequests = 100

	var wg sync.WaitGroup
	start := make(chan struct{})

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

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			responseObject := StartSession("ead6b71a6604dc1831b0fad5e9b90600bf37b6efde1f6eeb8b24a50e7b325d80", "")

			t.Logf("Error: %v", responseObject)
		}()
	}

	close(start)
	wg.Wait()
}
