package main

import "fmt"

// methods in go
// methods are the function that have a receiver
// what is receiver?
// receiver is the type on which the method is defined

// type
type Person struct {
	Name string
	Age  int
}

// value receiver
func (p Person) greet() {
	fmt.Println("Hello", p.Name)
}

// pointer receiver
func (p *Person) birthday() {
	p.Age++
}

func main() {
	fmt.Println("Hello World")
	person := Person{
		Name: "John",
		Age:  30,
	}
	person.greet()
	person.birthday()
	fmt.Println(person.Age)
}
