package main

/*
------------------------------------------------------------
🔍 MEMORY MANAGEMENT IN GOLANG
------------------------------------------------------------

Go uses **automatic memory management** with a **garbage collector** (GC).
You don't manually allocate or free memory like in C/C++; instead, Go decides 
whether to allocate variables on the stack or the heap through *escape analysis*.

The two key functions for memory allocation are:
    - new()
    - make()

------------------------------------------------------------
🧩 new():
------------------------------------------------------------

🔹 Purpose:
    Allocates zeroed storage for any type and returns a pointer to it.

🔹 Syntax:
    p := new(T)

🔹 Example:
    n := new(int)
    fmt.Println(*n) // 0 (zero value)
    *n = 42
    fmt.Println(*n) // 42

🔹 Returns:
    * Pointer to the allocated type (e.g., *int, *struct, etc.)

🔹 Behavior:
    - Allocates memory (usually on heap)
    - Initializes it to the type’s zero value
    - Does NOT initialize complex runtime structures (like maps or slices)

🔹 Common Use Case:
    When you explicitly need a pointer to a value type.
    Example: new(struct), new(int)

🔹 Note:
    In idiomatic Go, `new()` is rarely used; most allocations happen naturally
    through value assignment or composite literals.

🔹 Internally:
    Go may allocate the value on the stack or heap depending on escape analysis.
    You can check this using:
        go build -gcflags="-m"

------------------------------------------------------------
⚙️ make():
------------------------------------------------------------

🔹 Purpose:
    Allocates and initializes runtime data structures for:
        - slices
        - maps
        - channels

🔹 Syntax:
    make(T, args)

🔹 Examples:
    s := make([]int, 5)           // slice of length 5
    m := make(map[string]int)     // map
    c := make(chan int, 3)        // buffered channel

🔹 Returns:
    A *value* (not a pointer), fully initialized and ready to use.

🔹 Behavior:
    - Initializes underlying runtime structures.
    - For slices: allocates an internal array and returns a slice header (ptr, len, cap)
    - For maps: allocates a hash map
    - For channels: creates a channel queue

🔹 Common Use Case:
    When you need a usable (non-nil) slice, map, or channel.

------------------------------------------------------------
⚖️ new() vs make() DIFFERENCE TABLE
------------------------------------------------------------

| Feature       | new()                         | make()                          |
|----------------|-------------------------------|----------------------------------|
| Purpose        | Allocate zeroed memory        | Initialize built-in data types   |
| Returns        | Pointer to value (*T)         | Ready-to-use value (T)           |
| Used For       | Any type                      | Slices, Maps, Channels only      |
| Example        | p := new(int)                 | s := make([]int, 5)              |
| Default Output | *p == zero value              | Initialized object               |

Mnemonic:
    "new gives you a pointer, make gives you something ready to use."

------------------------------------------------------------
🧠 EXCEPTIONS & NICHE DETAILS
------------------------------------------------------------

- `new()` returns *pointer*, while `make()` never returns pointers.
- `make()` cannot be used for arrays, structs, or basic types.
- `new()` does not initialize runtime metadata — e.g., maps made with `new()` 
  will panic when used without initialization.
- `var m map[string]int` creates a nil map → writing to it causes panic.
  Use `m = make(map[string]int)` instead.
- Slices from `make([]T, n)` are safe to use immediately; 
  slices from `nil` must be appended before use.

------------------------------------------------------------
🧱 MEMORY ALLOCATION (STACK vs HEAP)
------------------------------------------------------------

Go automatically decides where to allocate:
- Stack → local, short-lived variables
- Heap → long-lived or referenced variables (escape analysis decides)

Example:
    func foo() *int {
        x := 10
        return &x // escapes, so x goes to heap
    }

------------------------------------------------------------
🧹 GARBAGE COLLECTION
------------------------------------------------------------

Go’s GC automatically frees memory on the heap that is no longer reachable.
The developer’s goal is not manual freeing, but minimizing heap pressure.

Performance Tip:
- Avoid unnecessary pointers.
- Reuse slices/buffers to reduce allocations.

------------------------------------------------------------
🧭 SUMMARY
------------------------------------------------------------

- `new(T)` → Allocates zeroed memory for type T → returns *pointer*.
- `make(T)` → Initializes slices/maps/channels → returns *value*.
- Other types → allocated automatically via declaration.
- Garbage Collector → Frees memory automatically.

Analogy:
    new()  → you get a key to an empty house (pointer to blank space)
    make() → you move into a furnished apartment (ready-to-use structure)
------------------------------------------------------------
*/

func main() {

}
