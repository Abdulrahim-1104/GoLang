package main

import "fmt"

type Speaker interface {
    Speak()
}

type Dog struct {
    Name string
}

func (d Dog) Speak() {
    fmt.Println("Woof!")
}

type Cat struct {
    Name string
}

func (c Cat) Speak() {
    fmt.Println("Meow!")
}

// interface as parameter but the parameter should implement the interface all methods
func makeSpeak(s Speaker) {
    s.Speak()
}

// go also have an empty interface
// empty interface is interface{} and it can hold any value
func printValue(v interface{}) {
    fmt.Println(v)
}

func main() {
    dog := Dog{Name: "Buddy"}
    cat := Cat{Name: "Kitty"}

    makeSpeak(dog)
    makeSpeak(cat)
	
	printValue("Hello")
	printValue(123)
	printValue(true)
}