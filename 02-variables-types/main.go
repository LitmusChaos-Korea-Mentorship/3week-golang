package main

import "fmt"

func main() {
	var name string = "Alice"
	var age int = 25
	city := "Seoul"
	score := 98.5
	isStudent := true

	// 실습
	var height int = 168 // 타입 선언형 var(변수를 의미)
	// var email string = 'jinus7949@gmail.com' // 이런 것도 되려나?
	// var isAdmin boolean = true

	var email string = "jinus7949@gmail.com"
	var isAdmin bool = true

	/*
	주석은 자바와 동일
	
	02-variables-types\main.go:14:21: more than one character in rune literal
	02-variables-types\main.go:15:14: undefined: boolean
	
	작은 따옴표는 character를 의미하는 것도 자바와 동일
	boolean이 아닌 bool로 표기 - 파이썬과 동일
	string의 대문자는 없는데, 원시형인 문자열 타입이 있는 것으로 보임

	에러가 난 시점만 보여주는게 아닌 실행했을 때 모든 오류를 보여줌. 
	컴파일 특징인데.. 인터프리터는 오류 난 시점에 정지됨
	근데 바로 실행되는 걸 보면 런타임/인터프리터 언어인 것으로 보임. 

	정답
	-> 가 아니라 GO의 장점: 압도적인 빌드 속도. 거의 인터프리터 언어 수준.
	-> 또한 run 과정에 컴파일 과정이 포함됨. 내가 본 2개의 오류는 컴파일 오류로 발생한 것
	-> 런타임 오류인지 컴파일 오류인지 구분이 없는데: main이 완전히 실행됐는지 여부로 판단 (print가 하나도 없으니 실행도 안된 것)
	*/
	fmt.Println("name:", name)
	fmt.Println("age:", age)
	fmt.Println("city:", city)
	fmt.Println("score:", score)
	fmt.Println("isStudent:", isStudent)

	age = age + 1
	fmt.Printf("%s is %d years old next year.\n", name, age)

	fmt.Printf("type of score: %T\n", score)
	fmt.Printf("score with one decimal place: %.1f\n", score)

	fmt.Println("height:", height)
	fmt.Println("email:", email)
	fmt.Println("isAdmin:", isAdmin)
}
