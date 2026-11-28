package calculator

import "fmt"

// Add adds two integers and returns the result
func Add(a, b int) int {
	fmt.Println("Addition:", a+b)
	return a + b
}

func Subtract(a, b int) int {
	fmt.Println("Subtraction:", a-b)
	return a - b
}
