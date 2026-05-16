package main

import (
	"fmt"
)

func greet(name string) string {
	return "안녕하세요, " + name + "님!"
}

func plus(a, b int) int {
	return a + b
}

func main() {
	fmt.Println(greet("Taeyoung"))

	result := plus(3, 4)

	fmt.Println("result:", result)
}
