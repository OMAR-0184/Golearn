package main

import (
	"bufio"   // Buffered input — used for efficient reading (esp. multi-line input)
	"fmt"     // For formatted I/O (Println, Printf, etc.)
	"os"      // Gives access to OS features (like stdin, stdout, files)
	"strconv" // String ↔ numeric conversions (ParseInt, ParseFloat, etc.)
	"strings" // For string manipulation (Trim, Split, etc.)
)

func main() {

	// --------------------------- INPUT HANDLING ---------------------------

	// bufio.NewReader allows reading entire lines from console input.
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter Your Name: ")

	// ReadString('\n') → reads input until newline character.
	// Returns: string + error
	name, _ := reader.ReadString('\n')

	// strings.TrimSpace removes \n, \r, and leading/trailing spaces.
	// Important: Without this, your input includes "\n", causing weird formatting or parse errors.
	name = strings.TrimSpace(name)

	fmt.Println("Welcome here,", name)

	// --------------------------- SECOND INPUT ---------------------------

	fmt.Print("Enter your rating: ")
	rating, _ := reader.ReadString('\n')
	rating = strings.TrimSpace(rating)

	// strconv.ParseFloat converts string → float64
	// Signature: func ParseFloat(s string, bitSize int) (float64, error)
	// bitSize = 32 or 64 (use 64 unless you have a reason for 32)
	// Returns value and an error (if string cannot be parsed as number)
	numRating, err := strconv.ParseFloat(rating, 64)

	// --------------------------- ERROR HANDLING ---------------------------

	// Idiomatic Go pattern: check error immediately after operation
	if err != nil {
		// panic() stops the program and prints stack trace.
		// Good for debugging; bad for user-facing code.
		// (Use fmt.Println("Invalid input") or return instead in real programs.)
		panic(err)
	} else {
		fmt.Println("Rating:", numRating)
	}

}
