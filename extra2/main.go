package main

import (
	"fmt"
	"os/user"
	"time"
)

// func kazu() {
// 	var i int = 1
// 	fmt.Println((i))
// }

func main2() {
	var (
		i    int     = 1
		f64  float64 = 1.2
		s    string  = "test"
		t, f bool    = true, false
	)
	fmt.Println(i, f64, s, t, f)
}

func main() {
	// kazu()
	main2()
	fmt.Println("Hello world!!!", time.Now())
	fmt.Println(user.Current())
}
