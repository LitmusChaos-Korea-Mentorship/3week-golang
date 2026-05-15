package main

import "fmt"

func main() {
	/*
	js의 슬라이스, java의 배열 동시 사용. 슬라이스는 array list지 않을까 싶음
	*/
	numbers := [3]int{10, 20, 30}
	fmt.Println("array:", numbers)
	fmt.Println("first number:", numbers[0])

	names := []string{"Alice", "Bob", "Carol"}
	names = append(names, "Dave")

	fmt.Println("slice:", names)
	fmt.Println("slice length:", len(names))

	// 뭔가 잡종같은 맵 타입.
	scores := map[string]int{
		"Alice": 90,
		"Bob":   75,
		"진우석": 100000, // 마지막에 쉼표 붙이는게 lint가 아닌 언어적 특성인 듯 05-collections\main.go:23:23: syntax error: unexpected newline in composite literal; possibly missing comma or }
	}
	scores["Carol"] = 88

	jwsScore, ok := scores["진우석"]
	if ok {
		fmt.Println("진우석 score:", jwsScore)
	}

	// var aver float64 = 0
	var aver int = 0
	for name, score := range scores {
		// aver += score // 과연 형변환이 될것인가.. GO의 철학은 암묵적 형변환 허용하지 않는다고 함.
		// 05-collections\main.go:35:3: invalid operation: aver += score (mismatched types float64 and int)
		aver += score
		fmt.Printf("%s: %d점\n", name, score)
	}
	fmt.Println("평균:", (aver/len(scores)))
}
