package main

import (
	"bufio" // bufio - buffered I/O, helps read input efficiently
	"fmt"   // fmt - for printing
	"os"    // os - operating system functions (like accessing keyboard input)
)

func main() {
	fmt.Println("Welcome")

	// ===== Creating a Reader =====
	// bufio.NewReader() - creates a reader to read input
	// os.Stdin - "Standard Input" (keyboard input)
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Enter the Name:")

	// ===== Reading Input =====
	// ReadString('\n') - reads until user presses Enter (\n = newline)
	// Returns TWO values: (input, error)
	//
	// ===== Comma OK / Error Pattern =====
	// name, err := reader.ReadString('\n')  ← full way
	// name, _   := reader.ReadString('\n')  ← using _ to ignore error
	//
	// _ (underscore) = "blank identifier" - tells Go "I don't need this value"
	// Go forces you to use all variables, _ lets you skip unwanted ones
	name, _ := reader.ReadString('\n')

	fmt.Println("Hello", name)

	// Check the type - it's a string
	fmt.Printf("Type of name: %T\n", name)
}
