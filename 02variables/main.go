package main

import "fmt"

// const - declares a constant (value that CANNOT change)
// Must assign value at declaration time
const pii float64 = 3.14

func main() {
	// ===== WAY 1: Full declaration =====
	// var keyword + name + type + value
	var username string = "Satvik"
	fmt.Println("Hello I am", username)

	// ===== WAY 2: Declaration without value =====
	// Go assigns a "zero value" automatically
	// bool → false, int → 0, string → "", float → 0.0
	var age bool
	fmt.Println(age) // prints: false

	// ===== WAY 3: Type inference =====
	// Go guesses the type from the value (no need to write type)
	var web = "satvik.com"
	fmt.Println("My Website is", web)

	// ===== WAY 4: Short declaration (:=) =====
	// Shortest way - only works INSIDE functions
	// Cannot use for constants or outside functions
	pi := 3.14
	fmt.Println(pi)

	// %T - format verb to print the TYPE of a variable
	fmt.Printf("Type of pii is %T\n", pii)
}
