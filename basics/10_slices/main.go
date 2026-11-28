package main

import "fmt"

func main() {
    // slices
	// a bracket with no size create a 
	arr := []int{1, 2, 3, 4, 5}
	fmt.Println(arr)

	// create a slice from an array
    // but the reference is shared so making changes to the slice will affect the original array
	arr2 := arr[1:3]
	fmt.Println(arr2)

	arr2[0] = 10
	fmt.Println(arr)
	
	// make([]type, length, capacity)
	numbers := make([]int, 3, 5)
	fmt.Println(numbers)
	fmt.Println(len(numbers))
	fmt.Println(cap(numbers))
	

	// adding elements to a slice
	numbers = append(numbers, 40)
	fmt.Println(numbers)
	fmt.Println(len(numbers))
	fmt.Println(cap(numbers))

	// if the capacity is not enough, it will be doubled
	numbers = append(numbers, 50)
	fmt.Println(numbers)
	fmt.Println(len(numbers))
	fmt.Println(cap(numbers))

	// copying slices used to get a new slice with the same elements
	numbers2 := make([]int, len(numbers))
	copy(numbers2, numbers)
	fmt.Println(numbers2)

	// removing elements from a slice
	// remove the element at index 2
	numbers = append(numbers[:2], numbers[3:]...)
	fmt.Println(numbers)


}
