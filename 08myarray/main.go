package main

import "fmt"

func main() {
	fmt.Println("===== ARRAYS =====")

	// ===== WHAT IS AN ARRAY? =====
	// A fixed-size collection of elements of the SAME type
	// Size is defined at creation and CANNOT change

	// ===== WAY 1: Declare then assign =====
	// [4]string = array of 4 strings
	// Index starts from 0
	var fruits [4]string
	fruits[0] = "Apple"  // index 0
	fruits[1] = "Mango"  // index 1
	fruits[3] = "Banana" // index 3 (skipped index 2)

	fmt.Println("Fruits List:", fruits)
	// Output: [Apple Mango  Banana]
	// Notice empty string at index 2 (zero value for string)

	// ===== len() =====
	// Returns the length (size) of the array
	fmt.Println("Length of Fruits List:", len(fruits)) // prints: 4

	// ===== WAY 2: Declare and initialize together =====
	// Values inside { } curly braces
	var vegs = [3]string{"potato", "cabbage", "broccoli"}

	fmt.Printf("Type: %T\n", vegs) // prints: [3]string
	fmt.Println("Vegs:", vegs)

	// ===== ACCESSING ELEMENTS =====
	fmt.Println("First veg:", vegs[0])  // potato
	fmt.Println("Last veg:", vegs[2])   // broccoli
}
