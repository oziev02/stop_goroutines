// через канал уведомления

package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{}) // закрытие канала = сигнал завершить работу

	go func() {
		for {
			select {
			case <-done:
				// когда канал закрыт - этот case сработает
				fmt.Println("[worker] stop by done channel")
				return
			default:
				fmt.Println("[worker] working…")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(700 * time.Millisecond)
	close(done)
	time.Sleep(200 * time.Millisecond)
}
