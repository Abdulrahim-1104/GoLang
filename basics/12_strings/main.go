package main

import "fmt"

func main() {
	// string in go lang
	name := "John"
	fmt.Println(name)

	// in Go lang string stores as utf-8 encoded bytes
	fmt.Println(len(name))
	
	// string with unicode characters
	unicodeName := "John 🚀"
	fmt.Println(unicodeName)
	fmt.Println(len(unicodeName))
	// john takes 4 bytes and 🚀 takes 4 bytes so total is 8

	// []rune(name) converts the string into a slice of Unicode code points.
	// rune means one Unicode character. even though the character takes multiple bytes
	runes := []rune(unicodeName)
	fmt.Println(len(runes))
	// john takes 4 runes and 🚀 takes 1 rune so total is 5

	// iterating over string
	for i, char := range unicodeName {
		fmt.Printf("Index: %d, Character: %c\n", i, char)
	}
	
	// iterating over runes
	for i, char := range runes {
		fmt.Printf("Index: %d, Character: %c\n", i, char)
	}
	name = "Go世界"

	// normal for loop iterates over bytes
	for i := 0; i < len(name); i++ {
		fmt.Printf("Index: %d, Character: %c\n", i, name[i])
	}

	// for range iterates over runes
	for index, value := range name {
		fmt.Printf("Index: %d, Character: %c\n", index, value)
	}

	// string concatenation
	str1 := "Hello"
	str2 := "World"
	str3 := str1 + " " + str2

	str4 := str1
	str4 += " " + str2
	fmt.Println(str3)
	fmt.Println(str4)

	// types of quotes
	// single quote
	singleQuote := 'J'
	fmt.Println(singleQuote)
	
	// double quote
	doubleQuote := "John"
	fmt.Println(doubleQuote)
	
	// backtick
	// A raw string doesn't process escape sequences such as \n.
	backtick := `John`
	fmt.Println(backtick)
}
