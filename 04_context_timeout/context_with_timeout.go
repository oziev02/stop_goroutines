package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// контекст автоматически отменится через 750ms
	ctx, cancel := context.WithTimeout(context.Background(), 750*time.Millisecond)
	defer cancel() // good practice: освобождаем ресурсы

	go func() {
		for {
			select {
			case <-ctx.Done():
				// отмена произойдёт автоматически по таймауту
				fmt.Println("[worker] stop by timeout:", ctx.Err())
				return
			default:
				fmt.Println("[worker] working…")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(1 * time.Second) // ждём, чтобы увидеть завершение
}
