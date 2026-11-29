```mermaid
graph TD
    A[Go program] --> B[Variables and values]

    B --> C[Compiler]
    C --> C1[Escape analysis]
    C1 --> C1a[Stack allocation when possible]
    C1 --> C1b[Heap allocation when needed]

    C --> D[Runtime allocator]
    D --> D1[Allocates heap objects]
    D --> D2[Reuses memory]
    D --> D3[Requests memory from OS when necessary]

    D --> E[Garbage collector]
    E --> E1[Finds roots]
    E --> E2[Traces pointers]
    E --> E3[Marks reachable objects]
    E --> E4[Sweeps unreachable objects]
    E --> E5[Makes memory reusable]
```

```
Go program
│
├── Variables and values
│
├── Compiler
│   └── Escape analysis
│       ├── Stack allocation when possible
│       └── Heap allocation when needed
│
├── Runtime allocator
│   ├── Allocates heap objects
│   ├── Reuses memory
│   └── Requests memory from OS when necessary
│
└── Garbage collector
    ├── Finds roots (roots are the place where the program to hold heap objects like global variables, stack variables, registers etc.)
    ├── Traces pointers
    ├── Marks reachable objects
    ├── Sweeps unreachable objects
    └── Makes memory reusable
```

Mark and Sweep Algorithm:
object 1 : live
object 2 : dead
object 3 : live
object 4 : dead

after reclamation:
object 1 : live
object 2 : free
object 3 : live
object 4 : free

The GC still needs brief stop-the-world pauses.

Stop-the-world means temporarily pausing application goroutines so the runtime can safely perform certain GC operations.
A write barrier is extra runtime work performed when pointers are changed during certain GC phases.

```go
// GOGC controls the trade-off between memory usage and GC CPU work.
// More memory can be allocated between GC cycles.
// Less memory is allocated between GC cycles.
// Default is 100, which means GC runs when heap size doubles.

GOGC=100

```

```go
// GOMEMLIMIT is a runtime memory limit.
// This is especially useful for services running inside containers with a memory limit.
GOMEMLIMIT=500MiB go run .
```
