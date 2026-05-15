package main

import "fmt"

func main() {
	score := 85

	if score >= 90 {
		fmt.Println("grade: A")
	} else if score >= 80 {
		fmt.Println("grade: B")
	} else if score >= 70 {
		fmt.Println("grade: C")
	} else {
		fmt.Println("grade: F")
	}

	day := "sat"
	// 이걸 보니 break의 필요성에 의문이 들긴하는..
	// 그렇다면 여러 바퀴나 여러 결과가 필요한 경우는 못씀
	switch day {
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}

	for i := 1; i <= 5; i++ {
		fmt.Printf("%d번째 반복\n", i)
	}

	n := 0
	// while 없는거 레전드 ㄷㄷ
	for n < 3 {
		fmt.Println("n =", n)
		n++
	}

	fruits := []string{"apple", "banana", "cherry"}
	for index, value := range fruits {
		fmt.Printf("[%d] %s\n", index, value)
	}

	for i:=2; i<=100; i+=2 {
		// fmt.Printf(i) -> int 타입을 문자열 자동 치환은 안해주나봄. 제약의 경계가 좀 애매한 듯.. 예측이 안감 파이썬스럽기도 하고.. 자바스럽기도 하고..
		fmt.Printf("%d ", i)
		if i % 10 == 0 {
			fmt.Printf("\n");
		} 
	}
}
