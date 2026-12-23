package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, wg *sync.WaitGroup) <-chan string {
	ch := make(chan string)

	wg.Add(1)

	go func() {
		defer wg.Done()
		defer close(ch)

		for j := 1; j <= 3; j++ {
			time.Sleep(time.Duration(id) * 200 * time.Millisecond)

			ch <- fmt.Sprintf("Worker %d: Result %d", id, j)
		}
	}()

	return ch
}

func fanIn(channels ...<-chan string) <-chan string {
	var wg sync.WaitGroup
	out := make(chan string)

	for _, ch := range channels {
		wg.Add(1)

		go func(c <-chan string) {
			defer wg.Done()

			for value := range c {
				out <- value
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	var workerWG sync.WaitGroup

	ch1 := worker(1, &workerWG)
	ch2 := worker(2, &workerWG)
	ch3 := worker(3, &workerWG)

	merged := fanIn(ch1, ch2, ch3)

	for result := range merged {
		fmt.Println(result)
	}

	workerWG.Wait()
}
