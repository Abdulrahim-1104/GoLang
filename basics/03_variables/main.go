package main

import "fmt"

func main() {
	// explicit declaration
	var name string = "John"	
	var age int = 30
	var isStudent bool = true
	var height float64 = 5.9

	// short declaration (go can infer the type)
	name3 := "John"
	age3 := 30
	isStudent3 := true
	height3 := 5.9

	// without initialization (zero values)
	var name4 string // for string the value is empty string ""
	var age4 int // for int the value is 0
	var isStudent4 bool // for bool the value is false
	var height4 float64 // for float64 the value is 0

	// type inference (go infers the type from the value)
	var age5 = 25
	var name5 = "John"
	var isActive5 = true

	// multiple variable declaration
	var (
		name6 = "John"
		age6 = 30
		isStudent6 = true
		height6 = 5.9
	)

	// constants
	const pi = 3.14
	const name7 = "John"

	// iota is a special identifier provided by Go that generates sequential integer values inside a constant declaration block.

	const (
		A = iota
		B
		C
	)
	const (
		a = iota
		b = iota
		c = iota
	)
	const (
		x = iota + 1
		y 
		z
	)

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)

	fmt.Println(name)
	fmt.Println(age)
	fmt.Println(isStudent)
	fmt.Println(height)

	fmt.Println(name3)
	fmt.Println(age3)
	fmt.Println(isStudent3)
	fmt.Println(height3)
	
	fmt.Println(name4)
	fmt.Println(age4)
	fmt.Println(isStudent4)
	fmt.Println(height4)
	
	fmt.Println(age5)
	fmt.Println(name5)
	fmt.Println(isActive5)
	
	fmt.Println(name6)
	fmt.Println(age6)
	fmt.Println(isStudent6)
	fmt.Println(height6)
}
