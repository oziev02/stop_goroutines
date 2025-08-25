// Goexit

package main

import (
	"fmt"
	"runtime"
)

func main() {
	done := make(chan struct{})

	go func() {
		defer close(done) // defer выполнится даже при Goexit
		fmt.Println("[worker] starting")
		// немедленно завершает только эту горутину
		runtime.Goexit()
		// код ниже никогда не выполнится
	}()

	<-done
	fmt.Println("[main] worker exited via Goexit")
}
