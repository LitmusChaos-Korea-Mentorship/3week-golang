package main

import (
	"errors"
	"fmt"
)

func greet(name string) string {
	return "안녕하세요, " + name + "님!"
}

func add(x, y int) int {
	return x + y
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없습니다")
	}
	return a / b, nil
}

func main() {
	fmt.Println("=====두 정수를 더하는 함수 테스트=====")
	result2 := add(10, 20)
	fmt.Println("result2:", result2)

	fmt.Println("==========")

	fmt.Println(greet("Alice"))

	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("result: %.2f\n", result)
	}

	result, err = divide(5, 0)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("result:", result)
}
