package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv" // strconv - string conversion package (string ↔ numbers)
	"strings" // strings - string manipulation (trim, split, etc.)
)

func main() {
	fmt.Println("Welcome to my pizza store")
	fmt.Println("Rate my pizza from 1 to 5")

	// Read user input
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	fmt.Println("Thank You:", input)

	// ===== PROBLEM =====
	// User input is ALWAYS a string (e.g., "4\n")
	// We need to convert it to a number to do math

	// ===== SOLUTION =====
	// Step 1: strings.TrimSpace() - removes \n (newline) and spaces
	//         "4\n" → "4"
	//
	// Step 2: strconv.ParseFloat() - converts string to float
	//         "4" → 4.0
	//         Second argument 64 = float64 precision

	num, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	// ===== ERROR HANDLING =====
	// If conversion fails (e.g., user types "abc"), err won't be nil
	// nil = "nothing" or "no error"
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Added 1 to rating:", num+1)
	}
}
