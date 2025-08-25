// Закрытие канала

package main

import (
	"fmt"
	"time"
)

func worker(jobs <-chan int) {
	// range автоматически завершится, когда канал закроется
	for n := range jobs {
		fmt.Println("[worker] got:", n)
		time.Sleep(150 * time.Millisecond)
	}
	fmt.Println("[worker] stop by closed jobs")
}

func main() {
	jobs := make(chan int, 4)
	go worker(jobs)

	// посылаем 5 задач
	for i := 1; i <= 5; i++ {
		jobs <- i
	}
	// закрытие канала = сигнал "задач больше не будет"
	close(jobs)

	time.Sleep(400 * time.Millisecond)
}
