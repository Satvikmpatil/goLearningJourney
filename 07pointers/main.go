package main

import "fmt"

func main() {
	// ===== WHAT IS A POINTER? =====
	// A pointer stores the MEMORY ADDRESS of another variable
	// Think of it like a house address - it tells you WHERE something lives

	// ===== DECLARING A POINTER =====
	// *int means "pointer to an int"
	// Zero value of pointer is nil (points to nothing)
	var ptr *int
	fmt.Println("Value of ptr is:", ptr) // prints: <nil>

	// ===== TWO IMPORTANT SYMBOLS =====
	// & (ampersand) = "address of" - gets the memory address
	// * (asterisk)  = "value at"   - gets the value at that address

	num := 24

	// ===== GETTING ADDRESS =====
	// &num = "give me the address where num is stored"
	var ptr2 = &num
	fmt.Println("Address stored in ptr2:", ptr2) // prints: 0x1400001234 (memory address)

	// ===== GETTING VALUE (Dereferencing) =====
	// *ptr2 = "give me the value at this address"
	fmt.Println("Value at the address:", *ptr2) // prints: 24

	// ===== MODIFYING VALUE THROUGH POINTER =====
	// Changes the ORIGINAL variable!
	*ptr2 = *ptr2 + 6 // same as: num = num + 6

	fmt.Println("Value of num is:", num) // prints: 30 (original changed!)
}
