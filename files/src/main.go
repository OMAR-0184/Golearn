package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Welcome to file handling")
	content := "Writing in the dest file to the source file"

	file, err := os.Create("../dest/test.txt")

	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, content)

	if err != nil {
		panic(err)
	}

	fmt.Println("Length written := ", length)

	defer file.Close()

	readFile("../dest/test.txt")

}

func readFile(fileName string) {
	databyte, err := os.ReadFile(fileName) // ioutil is depracated use os.ReadFile() instead

	if err != nil {
		panic(err)
	}

	fmt.Println("text data is := ", databyte)

	dataString := string(databyte)

	fmt.Println("String is := ", dataString)
}
