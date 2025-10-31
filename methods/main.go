package main

import "fmt"

// functions
func fibo(n int) int {
	if n == 0 {
		return 0
	}
	if n == 1 || n == 2 {
		return 1
	}
	return fibo(n-1) + fibo(n-2)
}

func greeting() {
	fmt.Println("Hello,from function")
}

func multiSum(values ...int) int {
	sum := 0
	for _, num := range values {
		sum = sum + num
	}
	return sum
}

//methods

type User struct {
	Name   string
	email  string
	age    int
	active bool
}

func (u User) getName() {
	fmt.Println("Name :- ", u.Name)
}
func (u User) getEmail() {
	fmt.Println("Email :- ", u.email)
}
func (u User) isActive() {
	fmt.Println("isActive :- ", u.active)
}

func main() {
	greeting()

	n := fibo(5)
	fmt.Println("fibo(5) :- ", n)

	sumOfNum := multiSum(1, 2, 3, 4, 5)
	fmt.Println("Sum of Numbers :- ", sumOfNum)

	omar := User{
		Name:   "Omar",
		email:  "omar@gmail.com",
		age:    22,
		active: true,
	}

	omar.getName()
	omar.getEmail()
	omar.isActive()

}
