package main

import "fmt"

func main() {
	mp := make(map[int]int)

	mp[1] = 2
	mp[2] = 1

	fmt.Println("map: ", mp)

	delete(mp, 1)

	fmt.Println("new map: ", mp)

	for idx,val := range mp{
		fmt.Println("key : ", idx, ", value: ", val)
	}
}
