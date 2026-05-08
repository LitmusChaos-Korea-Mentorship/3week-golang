package main

import "fmt"

func main() {
	numbers := [3]int{10, 20, 30}
	fmt.Println("array:", numbers)
	fmt.Println("first number:", numbers[0])

	names := []string{"Alice", "Bob", "Carol"}
	names = append(names, "Dave")

	fmt.Println("slice:", names)
	fmt.Println("slice length:", len(names))

	scores := map[string]int{
		"Alice": 90,
		"Bob":   75,
	}
	scores["Carol"] = 88

	scores["Yoonseo"] = 13

	aliceScore, ok := scores["Alice"]
	if ok {
		fmt.Println("Alice score:", aliceScore)
	}

	for name, score := range scores {
		fmt.Printf("%s: %d점\n", name, score)
	}

	var totalScore int
	for _, score := range scores {
		totalScore += score
	}
	fmt.Println("totalScore:", totalScore)
	fmt.Println("averageScore:", float64(totalScore)/float64(len(scores)))
}
