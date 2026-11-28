package main

import "fmt"

func main() {
	// basic for loop
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	
	// while loop
	i := 0
	for i < 5 {
		fmt.Println(i)
		i++
	}
	
	// infinite loop
	// for {
	// 	fmt.Println("Infinite loop")
	// }

	// for range loop

	for i := range 6 {
		fmt.Println(i)
	}


	// for range loop with array
	arr := []int{1, 2, 3, 4, 5}
	for i, v := range arr {
		fmt.Println(i, v)
	}

	// for range loop with map
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	for k, v := range m {
		fmt.Println(k, v)
	}

	// nested loops
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Println(i, j)
		}
	}
}
