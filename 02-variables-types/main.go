package main

import "fmt"

func main() {
	var name string = "Alice"
	var age int = 25
	city := "Seoul"
	height := 173
	score := 98.5
	email := "cshcho99@gmail.com"
	isStudent := true
	isAdmin := false

	fmt.Println("name:", name)
	fmt.Println("age:", age)
	fmt.Println("city:", city)
	fmt.Println("height:", height)
	fmt.Println("score:", score)
	fmt.Println("email:", email)
	fmt.Println("isStudent:", isStudent)
	fmt.Println("isAdmin:", isAdmin)

	age = age + 1
	fmt.Printf("%s is %d years old next year.\n", name, age)

	fmt.Printf("type of score: %T\n", score)
	fmt.Printf("score with one decimal place: %.1f\n", score)
}
