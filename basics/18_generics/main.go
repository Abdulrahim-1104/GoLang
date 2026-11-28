package main

import "fmt"

// using type parameter
func First[T any](items []T) T {
    return items[0]
}

// using type constraint
func Add[T int | int64 | float64](a, b T) T {
    return a + b
}

// creating custom type constraint
type Number interface {
    int | int64 | float64
}

func AddNumbers[T Number](a, b T) T {
    return a + b
}

// Using ~ in constraints
// but without ~, it would only accept int and int64 types not CustomInteger.
type CustomInteger interface {
    ~int | ~int64
}

func AddIntegers[T CustomInteger](a, b T) T {
    return a + b
}

// multiple type parameters
func Pair[T any, U any](a T, b U) (T, U) {
    return a, b
}

// comparable constraint
func Contains[T comparable](items []T, item T) bool {
    for _, i := range items {
        if i == item {
            return true
        }
    }
    return false
}

func main() {
	fmt.Println("Hello World")
	fmt.Println(First([]int{1, 2, 3}))
	fmt.Println(First([]string{"a", "b", "c"}))
	fmt.Println(Add(1, 2))
	fmt.Println(Add(1.5, 2.5))
	// fmt.Println(Add[string]("a", "b")) // string doesn't satisfy int | int64 | float64
	fmt.Println(AddNumbers(1, 2))
	fmt.Println(AddNumbers(1.5, 2.5))
	fmt.Println(AddIntegers(1, 2))
	fmt.Println(AddIntegers(int64(1), int64(2)))

	
	fmt.Println(Pair(1, "a"))
	fmt.Println(Contains([]int{1, 2, 3}, 1))
	fmt.Println(Contains([]string{"a", "b", "c"}, "a"))
}
