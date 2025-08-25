// Выход по условию

package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

func main() {
	var stop int32 // атомарный флаг (0 = работаем, 1 = пора остановиться)

	go func() {
		for {
			// горутина сама проверяет флаг
			if atomic.LoadInt32(&stop) == 1 {
				fmt.Println("[worker] stop by condition")
				return // естественный выход
			}
			fmt.Println("[worker] working…")
			time.Sleep(200 * time.Millisecond)
		}
	}()

	time.Sleep(700 * time.Millisecond)
	// из main ставим флаг = 1 → воркер сам заметит и завершится
	atomic.StoreInt32(&stop, 1)
	time.Sleep(200 * time.Millisecond)
}
