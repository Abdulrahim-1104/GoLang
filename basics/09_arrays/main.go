package main

import "fmt"

func main() {

	// array declaration
	var arr [3]int
	fmt.Println(arr)
	
	arr = [3]int{1, 2, 3}
	fmt.Println(arr)

	// array initialization
	arr2 := [3]int{4, 5, 6}
	fmt.Println(arr2)

	// array initialization with ellipsis. lets go count the numbers
	numbers := [...]int{10, 20, 30, 40}
	fmt.Println(numbers)

	// loopings arrays
	for i := range len(numbers) {
		fmt.Println(numbers[i])
	}

	for _, number := range numbers {
		fmt.Println(number)
	}

	// copy all elements from numbers to numbers2
	numbers2 := numbers
	fmt.Println(numbers2)

}
