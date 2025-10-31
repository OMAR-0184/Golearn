package main

import "fmt"

/*
------------------------------------------------------------
📍 POINTERS IN GOLANG
------------------------------------------------------------

In Go, a **pointer** is a variable that holds the *memory address* of another variable.
They give you indirect access to data — you can read or modify the value stored elsewhere in memory.

------------------------------------------------------------
🧩 BASIC CONCEPT
------------------------------------------------------------

A variable stores a value.
A pointer stores the *address* of that value.

Example:
    var x int = 10
    var p *int = &x

Here:
    - `x` is a normal integer variable.
    - `&x` means “address of x”.
    - `p` is a pointer to an integer (type *int).

So:
    x  → 10
    p  → address of x (like 0xc0000140a8)
    *p → value stored at that address (10)

------------------------------------------------------------
🧠 SYMBOLS TO REMEMBER
------------------------------------------------------------

1. `&`  → "address of" operator
   Gets the memory address of a variable.

   Example:
       &x  → address (pointer)

2. `*`  → "dereference" operator
   Gets the actual value from a pointer.

   Example:
       *p  → value stored at the address

Mnemonic:
    & gives the address.
    * gives the value at the address.

------------------------------------------------------------
⚙️ DECLARING AND USING POINTERS
------------------------------------------------------------

Example:
    package main
    import "fmt"

    func main() {
        var x int = 5
        var p *int = &x     // p points to x

        fmt.Println("x =", x)     // 5
        fmt.Println("p =", p)     // memory address
        fmt.Println("*p =", *p)   // value at address (5)

        *p = 100                 // modify x through pointer
        fmt.Println("x =", x)     // 100
    }

Output:
    x = 5
    p = 0xc0000140a8
    *p = 5
    x = 100

------------------------------------------------------------
🏗️ CREATING POINTERS USING new()
------------------------------------------------------------

`new()` is often used to create a pointer to a zeroed value.

Example:
    p := new(int)
    fmt.Println(*p) // 0 (default value)
    *p = 50
    fmt.Println(*p) // 50

This allocates memory for an int, initializes it to 0,
and returns a pointer (*int).

------------------------------------------------------------
📦 POINTERS WITH STRUCTS
------------------------------------------------------------

Example:
    type Person struct {
        name string
        age  int
    }

    func main() {
        p := Person{"Omar", 21}
        q := &p // pointer to struct

        fmt.Println(q.name) // Go automatically dereferences → "Omar"
        q.age = 22
        fmt.Println(p.age)  // 22
    }

Go automatically handles pointer dereferencing for structs
and methods — you don’t need to write (*q).name.

------------------------------------------------------------
⚖️ VALUE TYPES vs REFERENCE TYPES
------------------------------------------------------------

In Go:
    - **Value types:** int, float, bool, string, array, struct
      → copies are independent; use pointers to modify originals.

    - **Reference types:** slices, maps, channels, functions
      → already reference underlying data, no pointer usually needed.

Example:
    func modifyValue(x int) {
        x = 100
    }

    func modifyPointer(x *int) {
        *x = 100
    }

    func main() {
        a := 10
        modifyValue(a)
        fmt.Println(a) // 10 (no change)

        modifyPointer(&a)
        fmt.Println(a) // 100 (changed)
    }

------------------------------------------------------------
🚀 POINTERS AND FUNCTIONS
------------------------------------------------------------

Passing a pointer to a function avoids copying large data structures.

Example:
    func increment(num *int) {
        *num = *num + 1
    }

    func main() {
        val := 5
        increment(&val)
        fmt.Println(val) // 6
    }

------------------------------------------------------------
🧩 NIL POINTERS
------------------------------------------------------------

A pointer that doesn’t point to any memory is `nil`.

Example:
    var p *int
    fmt.Println(p)   // <nil>

Dereferencing a nil pointer causes a runtime panic:
    fmt.Println(*p) // ❌ panic: invalid memory address

Always check if a pointer is nil before dereferencing.

------------------------------------------------------------
💡 SHORT POINTER NOTES FOR REVISION
------------------------------------------------------------

- `&x` → address of x
- `*p` → value at address p
- Pointer types: *int, *float64, *struct, etc.
- Zero value of a pointer → nil
- `new(T)` returns *T (pointer to zeroed T)
- Structs auto-dereference → p.name works even if p is *Person
- Functions can modify original variables using pointers
- Go has no pointer arithmetic (unlike C/C++)

------------------------------------------------------------
🧱 STACK vs HEAP (Escape Analysis)
------------------------------------------------------------

Go automatically decides whether a variable lives on the stack or heap.

Example:
    func createPointer() *int {
        x := 10
        return &x  // x escapes → moved to heap
    }

Variables that "escape" (used outside their defining scope)
are allocated on the heap. You can inspect this using:
    go build -gcflags="-m"

------------------------------------------------------------
🧹 GARBAGE COLLECTION AND POINTERS
------------------------------------------------------------

Go’s garbage collector automatically frees heap memory
once there are no live pointers referencing it.

Hence, no need to manually `delete` or `free`.

------------------------------------------------------------
⚙️ COMBINING POINTERS WITH make() TYPES
------------------------------------------------------------

You don’t use pointers to slices, maps, or channels usually, because:
- They are already *reference types*.
- Passing them around behaves like passing pointers.

Example:
    func modifySlice(s []int) {
        s[0] = 99
    }

    func main() {
        nums := make([]int, 3)
        nums[0] = 1
        modifySlice(nums)
        fmt.Println(nums) // [99 0 0]
    }

------------------------------------------------------------
🧭 SUMMARY
------------------------------------------------------------

- Pointers store memory addresses.
- `&` → address-of operator.
- `*` → dereference operator.
- `new(T)` → allocates memory, returns pointer.
- `nil` → uninitialized pointer.
- No pointer arithmetic in Go.
- Used for modifying data without copying.
- Garbage collector automatically frees memory.

Analogy:
    A pointer is like a remote control —
    it doesn’t hold the object, but it controls what’s inside it.
------------------------------------------------------------
*/

func main() {

	var ptr *int
	myNumber := 10
	ptr = &myNumber

	fmt.Println("Address of myNumber : ", ptr, ", And Value of myNumber: ", *ptr)

}
