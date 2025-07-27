package main

import (
	"fmt"
	"time"
)

func hello() {
	fmt.Println("Hello from Goroutine!")
}

func main() {
	go hello()
	fmt.Println("Main thread continues")
	time.Sleep(1 * time.Second)
}
