// отмена через контекст

package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// создаём контекст с функцией отмены
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():
				// сработает, когда вызовем cancel()
				fmt.Println("[worker] stop by context cancel:", ctx.Err())
				return
			default:
				fmt.Println("[worker] working…")
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	time.Sleep(700 * time.Millisecond)
	cancel() // отправляем сигнал отмены всем, кто слушает ctx.Done()
	time.Sleep(200 * time.Millisecond)
}
