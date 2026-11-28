package main

import "fmt"

type Person struct {
	name string
	age  int
}

func main() {
	person := Person{
		name: "John",
		age:  25,
	}
	fmt.Println(person)
	
	personPtr := &person

	
	fmt.Println(personPtr)
	fmt.Println(*personPtr)

	// both are same
	fmt.Println((*personPtr).name)
	fmt.Println(personPtr.name)

	// updating the value
	personPtr.name = "Jane"
	fmt.Println(person)
}
