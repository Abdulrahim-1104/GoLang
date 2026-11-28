package main

import "fmt"

func main() {
	// if statement
	if 5 > 3 {
		fmt.Println("5 is greater than 3")
	}

	// if else statement
	if 5 < 3 {
		fmt.Println("5 is less than 3")
	} else {
		fmt.Println("5 is not less than 3")
	}

	// if else if statement
	if 5 < 3 {
		fmt.Println("5 is less than 3")
	} else if 5 > 3 {
		fmt.Println("5 is greater than 3")
	} else {
		fmt.Println("5 is equal to 3")
	}

	// short statement with condition
	if result := 5 > 3; result {
		fmt.Println("5 is greater than 3")
	}

	if result := 5 - 3; result > 0 {
		fmt.Println("5 is greater than 3")
	}

	// switch statement
	switch 5 {
	case 1:
		fmt.Println("1")
	case 2:
		fmt.Println("2")
	case 3:
		fmt.Println("3")
	case 4:
		fmt.Println("4")
	case 5:
		fmt.Println("5")
	default:
		fmt.Println("default")
	}

	// switch with multiple cases
	switch 5 {
	case 1, 2, 3, 4:
		fmt.Println("1, 2, 3, 4")
	case 5:
		fmt.Println("5")
	default:
		fmt.Println("default")
	}

	// switch with no condition
	switch {
	case 5 > 3:
		fmt.Println("5 is greater than 3")
	case 5 < 3:
		fmt.Println("5 is less than 3")
	default:
		fmt.Println("default")
	}

	// defer (defers does not execute immediately, it executes when the function returns)
	// when defer keyword sees its not execute immediately its added to stack on the current function executed that stack executes like LIFO
	defer fmt.Println("defer")
	fmt.Println("end")

	fmt.Println("Main started")

	greet()

	fmt.Println("Main ending")
}


func greet() {
    fmt.Println("Greet started")

    defer fmt.Println("Greet deferred")

    fmt.Println("Greet ending")
}

