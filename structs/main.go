package main

import "fmt"

type User struct {
	Name   string
	Roll   int
	Email  string
	Status bool
	Age    int
}

func main() {
	// Option 1: Using field names (clear & safe)
	omar := User{
		Name:   "Omar",
		Roll:   72,
		Email:  "omar2016lyf@gmail.com",
		Status: true,
		Age:    22,
	}

	// Use Printf for formatted output
	fmt.Printf("User 1: %+v\n", omar)
}

/*
------------------------------------------------------------
🏗️ STRUCTS IN GOLANG
------------------------------------------------------------

A **struct** (short for "structure") is a composite data type in Go that groups
together related values (called *fields*) under one type.

Structs are the foundation of object-like programming in Go. They are used to
represent real-world entities, define models, and enable methods with receivers.

------------------------------------------------------------
🧩 BASIC STRUCT SYNTAX
------------------------------------------------------------

Example:
    type Person struct {
        name string
        age  int
    }

    func main() {
        var p1 Person
        p1.name = "Omar"
        p1.age = 21
        fmt.Println(p1)
    }

Output:
    {Omar 21}

Here:
- `type Person struct {...}` → defines a new type
- `name`, `age` → fields
- Fields can be of any type (even other structs)

------------------------------------------------------------
🧱 STRUCT INITIALIZATION METHODS
------------------------------------------------------------

1. **Zero-value struct**
   ```go
   var p Person
   fmt.Println(p)  // {"" 0}
*/
