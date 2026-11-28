package main

import "fmt"

// func is a keyword that is used to define a function

// basic function
func greet() {
	fmt.Println("Hello World")
}

// function with parameters
func greetWithName(name string) {
	fmt.Println("Hello", name)
}

// function with multiple parameters with same type
func greetWithFirstNameAndLastName(firstName, lastName string) {
	fmt.Println("Hello", firstName, lastName)
}

// function with return value
func add(a, b int) int {
	return a + b
}

// function with multiple return values
func addAndMultiply(a, b int) (int, int) {
	return a + b, a * b
}
// named return values
func addAndMultiplyNamed(a, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return
}

// variadic functions (kind of like rest parameters in JavaScript)
func sumNumbers(numbers ...int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

// anonymous functions
var addAnonymous = func(a, b int) int {
	return a + b
}

// higher order functions
func applyOperation(operation func(int, int) int, a, b int) int {
	return operation(a, b)
}

// closures
func counter() func() int {
    count := 0

    return func() int {
        count++
        return count
    }
}


func main() {
	greet()
	greetWithName("John")
	greetWithFirstNameAndLastName("John", "Doe")
	add(1, 2)

	add, multiply := addAndMultiply(1, 2)
	fmt.Println(add, multiply)

	// avoiding unused variables
	_, multiply = addAndMultiply(1, 2)
	fmt.Println(multiply)

	// using named return values
	sum, product := addAndMultiplyNamed(1, 2)
	fmt.Println(sum, product)
	
	// using variadic functions
	fmt.Println(sumNumbers(1, 2, 3, 4, 5))
	
	// using anonymous functions
	fmt.Println(addAnonymous(1, 2))
	
	// using higher order functions
	fmt.Println(applyOperation(addAnonymous, 1, 2))
	
	// using closures
	multiplier := counter()
	fmt.Println(multiplier())
	fmt.Println(multiplier())
	fmt.Println(multiplier())
}

