# Compiler Internal Architecture Flow

![alt text](/assets/compiler_architecture.png)

# Parsing

The parsing is a phase where the compiler reads the code and converts it into a compiler understanable format.

## Lexical Analysis

The Lexical Analysis(tokenizer) is a phase where the compiler reads the code and converts it into a stream of tokens.

## Syntax Analysis

The Syntax Analysis is a phase where the compiler reads the stream of tokens and converts it into a parse tree. Which can be used to generate the abstract syntax tree(AST).

# Type Checking

The Type Checking is a phase where the compiler checks the validation of the code like whether the operations are valid or not.
Examples:

1. checks if the variables are declared before use
2. checks if function parameters are passed correctly
3. does the function return the correct type
4. whether its satisfied the interface constraints etc...

# IR (Intermediate Representation) Construction

The IR is a phase where the compiler converts the AST into a intermediate representation which is compiler understandable.
Since the source code is human readable and the machine code is machine readable, the IR is the bridge between them.

# Middle End Optimization

The Middle End Optimization is a phase where the compiler optimizes the IR to make it more efficient.

## Constant Folding

Constant Folding is a technique where the compiler can calculate the result at the compile time its replace that value

Examples:

```go
const a = 1 + 2 // a will be replaced with 3
```

## Dead Code Elimination

Dead Code Elimination is a technique where the compiler removes the code that is never executed.

Examples:

```go
func main() {
    if false {
        fmt.Println("This will never be printed")
    }
}
```

## Function Inlining

Function Inlining is a technique where the compiler replaces a function call with the actual function code.
Which reduces the function call overhead.

Examples:

```go
func add(a, b int) int {
    return a + b
}

func main() {
    result := add(1, 2)
}
// after inlining the result will be 3 in the main function itslef
```

## Escape Analysis

Escape Analysis is a technique where the compiler determines whether a variable should be allocated on the stack or the heap based on the variable's usage patterns.

Examples:

```go
func main() {
    x := 1
    fmt.Println(x)
}
// after escape analysis the variable x will be allocated on the stack since it is not escaping the function scope.
```

# Walk

The Walk phase is a phase where the highlevel code is converted into a lowlevel code.

Examples: range function are converted into for loops

```go
func main() {
    for _, v := range []int{1, 2, 3} {
        fmt.Println(v)
    }
}
```

# SSA (Static Single Assignment)

SSA is a phase where the compiler converts the IR into a static single assignment form.
Which means that each variable is assigned only once.
Its used for better optimization and analysis.

```go
func main() {
    x := 1
    x = 2
    fmt.Println(x)
}
// converts this to
x1 := 1
x2 := 2
```

# Machine Specific Optimization

This is a phase where the compiler optimizes the code for a specific machine architecture like x86, ARM, etc...
This is the acutal running process code optimization.

# Assembly & Object File

This is a phase where the compiler converts the optimized code into assembly code and then into object code.
Which we got the machine code which is executable by the machine.

# Linking

This is a phase where the compiler links the object code with the standard library and other dependencies to create an executable file.
Since the file will depends on dependencies or the local files.

This are all the phases of the compiler.
