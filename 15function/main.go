package main

import "fmt"

func main() {
	fmt.Println("===== Functions =====")

	// ===== CALLING FUNCTIONS =====
	fmt.Println("2 + 4 =", add(2, 4))

	greet()

	sum, message := proadder(2, 3, 4, 5)
	fmt.Println("Sum:", sum)
	fmt.Println("Message:", message)
}

// ===== BASIC FUNCTION =====
// func functionName(params) returnType { }
// Parameters: a int, b int (or a, b int if same type)
func add(a int, b int) int {
	return a + b
}

// ===== FUNCTION WITH NO RETURN =====
// No return type specified
func greet() {
	fmt.Println("Hello!")
}

// ===== VARIADIC FUNCTION =====
// ...type means "any number of arguments"
// val ...int = accepts 0 or more integers (becomes a slice inside)
//
// ===== MULTIPLE RETURN VALUES =====
// Go can return multiple values! (int, string)
func proadder(val ...int) (int, string) {
	sum := 0
	for _, v := range val {
		sum += v
	}
	return sum, "Sum calculated successfully"
}

// ===== NAMED RETURN VALUES =====
// Can name return variables - auto returned with just "return"
func divide(a, b int) (result int, err string) {
	if b == 0 {
		err = "Cannot divide by zero"
		return // returns result=0, err="Cannot divide..."
	}
	result = a / b
	return // returns result, err=""
}
