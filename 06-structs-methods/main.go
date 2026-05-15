package main

import "fmt"

type Person struct {
	Name string
	Age  int
	City string
	Email string
}

func (p Person) Introduce() string {
	return fmt.Sprintf("저는 %s이고 %d살입니다. 사는 곳은 %s입니다. (이메일: %s)", p.Name, p.Age, p.City, p.Email)
}

// 값 연결 - 얕은 참조 (값만 가져옴)
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// 포인터 연결 - 깊은 참조 (주소에 직접 접근하여 값 변경 가능)
func (p *Person) HaveBirthday() {
	p.Age++
}

func main() {
	person := Person{
		Name: "Alice",
		Age:  20,
		City: "Seoul",
		Email: "jinus7949@gmail.com",
	}

	fmt.Println(person.Introduce())

	if person.IsAdult() {
		fmt.Println(person.Name, "is an adult.")
	}

	person.HaveBirthday()
	fmt.Println("after birthday:", person.Age)
}
