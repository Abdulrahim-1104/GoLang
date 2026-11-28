package main

import "fmt"

func main() {

	// pointer declaration
	var ptrx *int
	fmt.Println(ptrx)
	//fmt.Println(*ptrx) // panic: runtime error: invalid memory address or nil pointer dereference


	// pointer initialization
    x := 10
	ptr := &x

	fmt.Println(x)
	fmt.Println(*ptr)
    fmt.Println(ptr)

	// pointer reassignment
	age := 25
	ptr = &age
	*ptr = 40

	fmt.Println(age)

	// pass by value
	changeAge(age)
	fmt.Println(age)

	// pass by reference
	changeAgePtr(&age)
	fmt.Println(age)
	
}


// pass by value
func changeAge(age int) {
    age = 30
}

// pass by reference
func changeAgePtr(age *int) {
    *age = 30
}