package main

import "fmt"

var globalVar = "visible everywhere"

// Lifetime is the duration a variable exists in memory:
// Global (package-level) variables live for the entire program.
// Local variables live until their function returns, unless they "escape" (referenced by a pointer or goroutine).

func main() {

	{
		var blockVariable = "visible in this block only"
		fmt.Println("blockVariable = ", blockVariable, ", global= ", globalVar)
	}

	fmt.Println("globalVar= ", globalVar)
	//fmt.Println(blockVariable). will give error cuz it's scope is till the block it's in

	//Variable of different types
	var username string = "Omar"
	fmt.Print("Name: ", username)
	fmt.Printf(". Variable type is: %T \n", username)

	var isLoggedin bool = true
	fmt.Print("isLoggedIn: ", isLoggedin)
	fmt.Printf(". Variable type is: %T \n", isLoggedin)

	//we can also use shorthand form
	roll := 72
	fmt.Println("roll : ", roll)

	// Important rules for Shorthand declaration:
	// Can only be used inside functions, not at package level.
	// At least one variable on the left must be new:
	x, y := 10, 20
	x, y = y, x
	fmt.Println("x = ", x, "y = ", y)
	z, y := x, y
	fmt.Println("z= ", z, "y= ", y)

	//const
	const pi = 3.14
	//can't do <pi = 5> now can't reassign constant

	//Grouped Declaration
	var (
		day  = "Saturday"
		date = "17-10-2025"
		num  = 10.456
	)
	fmt.Println("day : ", day, ", date: ", date, ", num: ", num)
}
