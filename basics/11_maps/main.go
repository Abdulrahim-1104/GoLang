package main

import "fmt"

// maps are used to store the data in the key value format
func main() {
	// creating a map
	ages := map[string]int{
		"John":  25,
		"David": 30,
		"Alex":  28,
	}
	fmt.Println(ages)

	// creating map using the make function
	ages2 := make(map[string]int)
	ages2["John"] = 25
	ages2["David"] = 30
	ages2["Alex"] = 28
	fmt.Println(ages2)

	// using var keyword
	// map using declared the var with no initial value consider as the <nil>
	var ages3 map[string]int
	// ages3["John"] = 25 // this will throw a panic
	ages3 = make(map[string]int)
	ages3["John"] = 25
	ages3["David"] = 30
	ages3["Alex"] = 28
	fmt.Println(ages3)

	// what happen if we access a key that doesn't exist
	fmt.Println(ages3["NonExistentKey"]) // returns 0

	// what if the key has 0 value 
	// go provides a way to check if a key exists in a map
	value, exists := ages3["NonExistentKey"]
	fmt.Println(value, exists) // returns 0 false

	// deleting map entries
	delete(ages3, "David") // delete its value and the out may vary 
	delete(ages3, "NonExistentKey") // delete does not do nothing 
	fmt.Println(ages3["NonExistentKey"]) // returns 0

	// iterating map over a range 

	for key, value := range ages3 {
		fmt.Println(key, value)
	}

	// map is the reference based data type when we pass it and modify the map the orignal map also get changed


}
