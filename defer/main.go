package main

//function with defer keyword executes at last and work as lifo

import "fmt"

func main() {

	defer fmt.Println("hello")
	defer fmt.Println("omar")
	fmt.Println("world")

}
