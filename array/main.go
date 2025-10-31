package main

import "fmt"

func main() {
	fmt.Println("Welcome to Array in golang")

	var fruits [4]string

	fruits[0] = "Apple"
	fruits[1] = "Orange"
	fruits[2] = "Banana"
	fruits[3] = "Peach"

	fmt.Println("list of fruits : ", fruits, ",  len : ", len(fruits))

	var names = []string{"omar", "ariyan"}

	fmt.Printf("type: %T \n", names)

	names = append(names, "khairul")

	fmt.Println("names: ", names)

	rangedList := append(names[1:2])

	fmt.Println("rangedList : ", rangedList)

	//dynaic array creation

	numbers := make([]int, 4)

	numbers[0] = 1
	numbers[1] = 2

	fmt.Println("numbers: ", numbers)

	numbers = append(numbers, 34, 33, 2, 4, 5, 4)

	fmt.Println("new numbers: ", numbers)

	//removing a value
	index := 2
	numbers = append(numbers[:index], numbers[index+1:]...)

	fmt.Println("new number after removing element at index 2 : ", numbers)

	for idx, num := range numbers {
		fmt.Println("index: ", idx, "number: ", num)
	}

}
