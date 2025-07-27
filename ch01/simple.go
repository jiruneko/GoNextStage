package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Println("Hello Go!!!", i)
	}

	age := 18
	if age >= 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a not adult")
	}
}
