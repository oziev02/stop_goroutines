package main

import (
	"fmt"
	"time"
)

func worker(stopAfter int) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	count := 0

	for range ticker.C {
		count++
		fmt.Println("[worker] tick", count)
		if count >= stopAfter {
			// обычный return завершает работу горутины
			fmt.Println("[worker] return (natural stop)")
			return
		}
	}
}

func main() {
	go worker(5) // воркер сам остановится через 5 итераций
	time.Sleep(700 * time.Millisecond)
}
