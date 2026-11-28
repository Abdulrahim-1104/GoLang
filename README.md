# 🚀 What is Go?

Go is an open-source, statically typed, compiled programming language developed at Google. It was designed to make it easier to build efficient, reliable, and maintainable software, especially large backend systems and network services.

---

# 📦 Packages and Modules

## 📁 What is a Package?

A Package is Go's fundamental unit for organizing and reusing code which is a collection of files.

- Every file inside a package must have the same package name.
- We need to mention `package <package_name>` at the top of the file.

## 📦 What is a Module?

A Module is a collection of related packages managed as a single versioned unit.

### 🔗 What is Module Path?

A module path is a string that uniquely identifies a module. It is used to import packages from other modules.

### 🔠 Capitalization in Go

- 🌍 Public: Capitalized
- 🔒 Private: Lowercase

### ⚙️ Things to Know About the Go Modules System

See the main thing is Go does not have a central package registry like npm or pip. Instead its used a module system with the unique module path to import packages from other modules to share and manage dependencies.

So we usually import it via a GitHub naming like `github.com/gin-gonic/gin`.

When we run the Go file this checks whether the module is already downloaded or not. If not it downloads the module and stores it in the go mod cache.

And we can also explicitly download the module using the `go get` command.

```bash
go get github.com/gin-gonic/gin
```

So for the unique name we prefer to use the GitHub username as the module path most of the time so if not present its Go and grab.

---

# 🧮 Variables in Go

- `var` is used to declare a variable.
- `const` is used to declare a constant.
- `:=` is used to declare a variable and infer the type from the value.

### 💡 Examples

```go
var name string = "John"
const PI = 3.14
name := "John"
```

---

# 🛠️ Functions in Go

`func` is used to declare a function.

Mention data type of parameters and return type.

### 💡 Examples

```go
func add(a int, b int) int {
    return a + b
}
```

---

# 🔁 Loops in Go

`for` is used to declare a loop.

Using `for` we can achieve different types of loops like for loop, while loop, etc.

### 💡 Examples

```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

x := 0
for x < 10 {
    fmt.Println(x)
    x++
}
```

---

# 🔀 Conditionals in Go

- `if` is used to declare a conditional.
- `else` is used to declare an else block.
- `else if` is used to declare an else if block.
- `switch` is used to declare a switch statement.

### 💡 Examples

```go
if x > 10 {
    fmt.Println("x is greater than 10")
} else if x < 10 {
    fmt.Println("x is less than 10")
} else {
    fmt.Println("x is equal to 10")
}

switch x {
case 10:
    fmt.Println("x is equal to 10")
default:
    fmt.Println("x is not equal to 10")
}
```

---

# ⏳ Defer

`defer` is used to delay the execution of a statement until the current function returns.

### 💡 Examples

```go
func main() {
    defer fmt.Println("Hello")
    fmt.Println("World")
}
```

### 📤 Output

```text
World
Hello
```

---

# 🎯 Pointers in Go

Pointer is a variable that stores the memory address of another variable.

- `&` gets the memory address of a variable.
- `*` accesses the value stored at the address (dereferencing).

### 📋 Pointer Concepts

| Concept        | Meaning                           |
| -------------- | --------------------------------- |
| `&x`           | Gets the address of x             |
| `*ptr`         | Accesses the value at the address |
| `*int`         | Pointer to an integer             |
| `nil`          | Pointer contains no address       |
| `&variable`    | Creates a pointer to a variable   |
| `*ptr = value` | Modifies the pointed-to value     |

---

# 🏗️ Structs in Go

Struct allows us to create multiple related values into a single unit.

### 💡 Examples

```go
type Person struct {
    name string
    age  int
}
```

---

# 📚 Arrays in Go

Array is a fixed-size collection of elements of the same type.

### 💡 Examples

```go
arr := [3]int{1, 2, 3}
fmt.Println(arr)
```

---

# 🧩 Slices in Go

Slice is a dynamically-sized, flexible view into the elements of an array.

### 💡 Examples

```go
slice := []int{1, 2, 3, 4, 5}
fmt.Println(slice)
```

---

# 🗺️ Maps in Go

Map is a collection of key-value pairs.

### 💡 Examples

```go
ages := map[string]int{
    "John":  25,
    "David": 30,
    "Alex":  28,
}
fmt.Println(ages)
```

---

# 🔤 Strings in Go

String is a sequence of characters.

Go lang store strings as UTF-8 encoded bytes.

```
" " Interpreted string string Normal text
' ' Rune literal rune Single Unicode code point
` ` Raw string string Multiline or literal text
```

### 💡 Examples

```go
name := "John"
fmt.Println(name)
```

### 📏 String Length

- `len()` returns the number of bytes in the string.
- `runes()` returns the number of runes in the string.

### 🧰 String Functions

| Function               | Description                    |
| ---------------------- | ------------------------------ |
| `strings.Contains()`   | Checks whether text exists     |
| `strings.ToUpper()`    | Converts to uppercase          |
| `strings.ToLower()`    | Converts to lowercase          |
| `strings.TrimSpace()`  | Removes surrounding whitespace |
| `strings.ReplaceAll()` | Replaces matching text         |
| `strings.Split()`      | Splits a string into a slice   |
| `strings.Join()`       | Joins strings together         |
| `strings.HasPrefix()`  | Checks the beginning           |
| `strings.HasSuffix()`  | Checks the ending              |

---

# 🧠 Methods in Go

Methods are functions that have a receiver.

## 🎯 What is a Receiver?

Receiver is the type on which the method is defined.

### 💡 Examples

```go
type Person struct {
    Name string
    Age  int
}

func (p Person) greet() {
    fmt.Println("Hello", p.Name)
}
```

## ⚖️ Value Receiver vs Pointer Receiver

### 📦 Value Receiver

When you use a value receiver, a copy of the original value is passed to the method. Any modifications made inside the method do not affect the original value.

```go
func (p Person) greet() {
    fmt.Println("Hello", p.Name)
}
```

### 🎯 Pointer Receiver

When you use a pointer receiver, a pointer to the original value is passed to the method. Any modifications made inside the method affect the original value.

```go
func (p *Person) birthday() {
    p.Age++
}
```

---

# 🤝 Interfaces in Go

The inteface is used to declare the behavior of the object.

In a interface we decalre a list of methods and we expect the object to implement those methods.

by passing the object itself go can predict the behavior of the object.

### 🏗️ Creating Interface

```go
type Speaker interface {
    Speak()
}
```

### 🚀 Using Interface

```go
func makeSpeak(s Speaker) {
    s.Speak()
}
```

---

# 🔍 Type Switches in Go

Type switches are used to check the type of a variable at runtime.

### 💡 Examples

```go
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
```

---

# 🪄 Stringers in Go

Stringers are used to convert a value to a string.

Its a custom string representation of a value.

what ever a type implements the `String()` method, it can be used as a stringer.

### 💡 Examples

```go
type Person struct {
    Name string
    Age  int
}

func (p Person) String() string {
    return fmt.Sprintf("%s is %d years old", p.Name, p.Age)
}
```

---

# ⚠️ Errors in Go

Errors are used to handle errors in Go.

Error is treated as a value rather than an exception.

`error` is a built-in interface type. Its definition is essentially:

```go
type error interface {
    Error() string
}
```

## ⚖️ Error vs Panic

- An error when an operation can fail as part of normal program behavior.
- A panic when an operation cannot fail and indicates a programming error.

### 📌 Error Handling

- `err == nil` means success.
- `err != nil` means failure.
- `errors.New()` creates a simple error.
- `fmt.Errorf()` creates formatted errors and can wrap another error using `%w`.
- `errors.Is()` checks for a specific error.
- `errors.As()` finds a specific error type.
- Custom error types let you attach structured information.
- `panic` is for exceptional situations, not normal failure handling.

---

# 🧬 Generics in Go

Generics are used to write reusable code that works with different types.

### 💡 Examples

```go
func genericFunction[T any](value T) {
    fmt.Println(value)
}
```

## 🎯 What is a Constraint?

A constraint is a type that restricts the types that can be used as type arguments in a generic function or type.

### 💡 Example

```go
type Number interface {
    int | float64
}
```

# 🚀 Goroutines in Go

Concurrency means multiple tasks are in progress during the same period. They may take turns or run at the same time.

A goroutine is a function that Go's runtime can execute concurrently with other goroutines.

```
Your Go program
│
├── Goroutine A ──┐
├── Goroutine B ──┤
├── Goroutine C ──┼── Go runtime scheduler
├── Goroutine D ──┤          │
└── Goroutine E ──┘          ▼
                       OS threads
                           │
                           ▼
                       CPU cores
```

A WaitGroup is a synchronization tool that lets one goroutine wait until a group of goroutines has finished.

### Race Condition

A race condition occurs when two or more goroutines access the same memory location concurrently, and at least one of them is writing to it, without proper synchronization.

### Data Race

A data race means multiple goroutines access the same memory at the same time, at least one access is a write, and the accesses are not properly synchronized.

#### Build with race detector

```bash
go run -race main.go
```

### A mutex (mutual exclusion lock)

A mutex is a synchronization primitive that allows only one goroutine to access a shared resource at a time.

# Channels in Go

Channel is a way of communicating between goroutines instead of sharing variable and using mutexes.

```go
package main

import "fmt"

func main() {
    // Create a channel
    ch := make(chan int)

    // Send a value to the channel
    go func() {
        ch <- 42
    }()

    // Receive a value from the channel
    value := <-ch
    fmt.Println(value)
}
```

### Unbuffered Channel

An unbuffered channel is a channel where sending and receiving must happen together. The sender blocks until a receiver is ready, and the receiver blocks until a sender is ready.

1. The main goroutine creates an unbuffered channel.
2. The goroutine tries to send 10 using ch <- 10.
3. The sender waits because no receiver is ready yet.
4. The main goroutine receives using <-ch.
5. The value is transferred, and both goroutines can continue.

### Buffered Channel

A buffered channel has a capacity, allowing multiple values to be stored without blocking the sender until the buffer is full.

1. The main goroutine creates a buffered channel with capacity 2.
2. The goroutine sends 10 and 20 without blocking because the buffer has space.
3. The main goroutine receives 10 and 20.
4. The value is transferred, and both goroutines can continue.
5. if the main goroutine tries to receive more values than the buffer can hold, it will block.

### Deadlock

A deadlock means the program cannot make progress because goroutines are waiting for something that will never happen.

## Range and Close in channels

Range in channels is used to iterate over the values in a channel until the channel is closed.
Close is used to close a channel when no more values will be sent.

```go
package main

import "fmt"

func main() {
    // Create a channel
    ch := make(chan int)

    // Send a value to the channel
    go func() {
        ch <- 42
        close(ch) // Close the channel to signal that no more values will be sent
    }()

    // Receive a value from the channel
    for value := range ch {
        fmt.Println(value)
    }
}
```

### Channel state

| State                       | Meaning                                                     |
| --------------------------- | ----------------------------------------------------------- |
| Open                        | Values may still be sent                                    |
| Closed with buffered values | No more sends, but existing values can be received          |
| Closed and empty            | Receives return immediately with zero value and ok == false |

## Channel directions

`chan<- int` — Send-only channel

`<-chan int` — Receive-only channel
