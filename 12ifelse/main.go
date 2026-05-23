package main

import "fmt"

func main() {
	fmt.Println("===== If & Else =====")

	num := 7
	var result string

	// ===== BASIC IF-ELSE =====
	// if condition { } else if condition { } else { }
	// NO parentheses () around condition (unlike C/Java)
	// Curly braces {} are REQUIRED

	if num < 5 {
		result = "Num is less than 5"
	} else if num == 5 {
		result = "Num is equal to 5"
	} else {
		result = "Num is greater than 5"
	}
	fmt.Println(result)

	// ===== IF WITH SHORT STATEMENT =====
	// Can declare variable in if statement
	// Variable exists ONLY inside the if-else block (scoped)
	// Syntax: if initialization; condition { }

	if num2 := 9; num2 < 0 {
		fmt.Println("Num2 is negative")
	} else {
		fmt.Println("Num2 is positive")
	}
	// fmt.Println(num2)  // ❌ ERROR! num2 doesn't exist here

	// ===== COMPARISON OPERATORS =====
	// ==  equal to
	// !=  not equal to
	// <   less than
	// >   greater than
	// <=  less than or equal
	// >=  greater than or equal

	// ===== LOGICAL OPERATORS =====
	// &&  AND (both must be true)
	// ||  OR (at least one true)
	// !   NOT (reverses true/false)

	age := 25
	hasLicense := true

	if age >= 18 && hasLicense {
		fmt.Println("You can drive!")
	}
}
