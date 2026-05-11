package main

import "fmt"

type Person struct {
	Name  string
	Age   int
	City  string
	email string
}

func (p Person) Introduce() string {
	return fmt.Sprintf("저는 %s이고 %d살입니다. 사는 곳은 %s입니다. 이메일은 %s입니다.", p.Name, p.Age, p.City, p.email)
}

func (p Person) IsAdult() bool {
	return p.Age >= 18
}

func (p *Person) HaveBirthday() {
	p.Age++
}

func main() {
	person := Person{
		Name:  "Alice",
		Age:   20,
		City:  "Seoul",
		email: "bht9011@gmail.com",
	}

	fmt.Println(person.Introduce())

	if person.IsAdult() {
		fmt.Println(person.Name, "is an adult.")
	}

	person.HaveBirthday()
	fmt.Println("after birthday:", person.Age)

	//`Person`에 `Email` 필드를 추가하고 `Introduce` 출력에 포함해 보세요.
	fmt.Println(person.Introduce())
}
