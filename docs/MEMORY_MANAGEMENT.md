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
    ├── Finds roots
    ├── Traces pointers
    ├── Marks reachable objects
    ├── Sweeps unreachable objects
    └── Makes memory reusable
```
