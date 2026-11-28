package main

import (
	"errors"
	"fmt"
)

// define custom error
var ErrNotFound = errors.New("not found")

func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("cannot divide by zero")
    }

    return a / b, nil
}

func main() {
	fmt.Println("Hello World")

	result, err := divide(10, 0)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(result)
	// Notice that return inside main exits main. If this code were inside another function, it would exit that function instead.
	// The error itself does not terminate execution. The caller decides whether to continue, retry, log, return, or stop.

	errr := findUser(100)

	if errors.Is(errr, ErrNotFound) {
		fmt.Println("User does not exist")
	}

	errrr := validateUser()
	if errrr != nil {
		fmt.Println("Error:", err)
	}

	
}


func findUser(id int) error {
	
	// using custom error
	if id == 100 {
		return ErrNotFound
	}

	return nil
}


type ValidationError struct {
    Field string
}

// Error method is used to define the string representation of the error
// This method is required to implement the error interface
func (e ValidationError) Error() string {
    return "invalid field: " + e.Field
}


func validateUser() error {
    return ValidationError{Field: "email"}
}