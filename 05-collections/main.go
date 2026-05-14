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
	scores["동준"] = 100

	aliceScore, ok := scores["Alice"]
	if ok {
		fmt.Println("Alice score:", aliceScore)
	}

	for name, score := range scores {
		fmt.Printf("%s: %d점\n", name, score)
	}

	sum := 0

	for _, score := range scores {
		sum += score
	}

	average := float64(sum) / float64(len(scores))

	fmt.Println("--------------------")
	fmt.Printf("총점: %d점\n", sum)
	fmt.Printf("전체 평균: %.2f점\n", average)

}
