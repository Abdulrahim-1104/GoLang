package main

import "fmt"

type User struct {
    Name string
    Age  int
}

// Stringer interface is used to define a custom string representation of a type
// It is used to print the object in a custom way

func (u User) String() string {
    return fmt.Sprintf("User: %s, Age: %d", u.Name, u.Age)
}

// we should not do this because it will cause a recursive call
// func (u User) String() string {
//     return fmt.Sprintf("%v", u)
// }

func main() {
    user := User{
        Name: "John",
        Age:  25,
    }

    fmt.Println(user)
}