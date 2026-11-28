package main

import "fmt"

type Speaker interface {
    Speak()
}

type Dog struct{}

func (d Dog) Speak() {
    fmt.Println("Woof!")
}

type Cat struct{}

func (c Cat) Speak() {
    fmt.Println("Meow!")
}

func checkSpeaker(s Speaker) {
    switch v := s.(type) {
    case Dog:
        fmt.Println("This is a dog")
        v.Speak()

    case Cat:
        fmt.Println("This is a cat")
        v.Speak()

    default:
        fmt.Println("Unknown type")
    }
}
func checkType(v any) {
    switch v.(type) {
    case int:
        fmt.Println("int")
    case string:
        fmt.Println("string")
    default:
        fmt.Println("Unknown type")
    }
}
func main() {
    checkSpeaker(Dog{})
    checkSpeaker(Cat{})
	
    checkType(1)
    checkType("hello")
    checkType(true)
}