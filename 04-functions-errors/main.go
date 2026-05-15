package main

import (
	"errors"
	"fmt"
)

func greet(name string) string {
	return "안녕하세요, " + name + "님!"
}

// 이게 된다고?
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("0으로 나눌 수 없습니다")
	}
	return a / b, nil
}
// 각각 어떤 걸 반환할지의 내용. 근데 저렇게 오류와 정상값을 동시 반환하면 예외처리가 또 필요할 거 같은데
func add(a, b int) (int, error) {
	return a+b, nil
}

func main() {
	fmt.Println(greet("Alice"))

	result, err := divide(10, 3)
	/* 
	nil이란..null이라는데 
	null과 달리 '값이 없음'이 아니라 '값이 초기값임'이라고 함
	GO언어는 NULL 안정성을 갖고 있음. 그래서 NULL이 아닌 초기값을 대입함. (코틀린스러움)
	어찌보면 자바스크립트의 undefined와 비슷함.
	nil인 경우에 기본값을 통해 널포인터 오류를 발생시키지 않음
	이에 대해 예외처리를 주로 if문을 통해 진행함
	디버깅엔 더 힘들듯함. 시스템 안정성엔 좋고
	nil 체크 안하면 컴파일 오류나게 하지는 못하나
	*/
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Printf("result: %.2f\n", result)
	}

	result, err = divide(5, 0)
	if err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("result:", result) // divide result의 기본값 0

	// 형변환 되는지
	var addResult int
	addResult, err = add(2, 3)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	
	fmt.Println("addResult:", addResult)
}
