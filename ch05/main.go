package main

import "fmt"

func main() {
	const Pi = 3.14159
	const Greeting = "Hello"
	const Year = 2025

	fmt.Println(Pi)
	fmt.Println(Greeting)
	fmt.Println(Year)
}

func greet() {
	fmt.Print("Hello")
	greet()
}

func greetByName(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

func add(a int, b int) int {
	return a + b
}
