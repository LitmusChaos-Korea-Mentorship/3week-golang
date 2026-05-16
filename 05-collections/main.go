package main

import "fmt"

func main() {

	names := []string{"Alice", "Bob", "Carol", "Taeyoung"}

	fmt.Println("slice:", names)

	scores := map[string]int{
		"Alice":    90,
		"Bob":      75,
		"Carol":    88,
		"Taeyoung": 95,
	}

	average := 0
	for _, score := range scores {
		average += score
	}
	average /= len(scores)

	fmt.Println("average score:", average)
}
