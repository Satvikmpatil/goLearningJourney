package main

/*
Question 5: Type Conversion (Float to Integer and Vice Versa)
Objective: Write a program that performs two sequential type conversions:
1. Read a floating-point number from the user and convert it to an integer.
2. Read an integer number from the user and convert it to a floating-point number.

Input: Two lines. The first line is a float (e.g., 12.95), and the second line is an integer (e.g., 7).
Output: Two lines. The first line is the converted integer value, and the second line is the converted float value.

Example:
Input:
12.95
7
Output:
12
7.0
*/

import "fmt"

func q05TypeConversion() {
	var floatNum float64
	var intNum int

	fmt.Println("Enter a floating-point number:")
	fmt.Scan(&floatNum)
	fmt.Println("Enter an integer:")
	fmt.Scan(&intNum)

	convertedInt := int(floatNum)
	convertedFloat := float64(intNum)

	fmt.Println("Float to Integer:", convertedInt)
	fmt.Printf("Integer to Float: %.1f\n", convertedFloat)
}
