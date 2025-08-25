// Паника + recover (анти-паттерн!)

package main

import (
	"fmt"
)

func main() {
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("[worker] recovered from panic:", r)
			}
			close(done)
		}()
		fmt.Println("[worker] starting")
		// плохой способ: использовать panic как "нормальный" стоп
		panic("do not use panic to stop work")
	}()

	<-done
	fmt.Println("[main] worker stopped via panic (anti-pattern)")
}
