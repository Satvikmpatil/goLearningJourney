package main

/*
Question 31: Factorial of a Number
Objective: Write a code to find the factorial of a number.
The factorial of n is calculated as n! = n × (n-1) × ... × 1.

Example:
Input: 5
Output: 120

Input: 0
Output: 1
*/

import "fmt"

func q31Factorial() {
	var n int
	fmt.Println("Enter a number:")
	fmt.Scan(&n)

	result := factorial(n)
	fmt.Printf("Factorial of %d is: %d\n", n, result)
}

func factorial(n int) int {
	if n <= 0 {
		return 1
	}
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}
	return result
}
