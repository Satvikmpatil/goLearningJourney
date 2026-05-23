package main

/*
Question 41: Factorial Using Recursion
Objective: Write a program to find the factorial using recursion.
Use recursion to calculate factorial.

Example:
Input: 5
Output: 120
*/

import "fmt"

func q41FactorialRecursion() {
	var n int
	fmt.Println("Enter a number:")
	fmt.Scan(&n)

	result := factorialRecursive(n)
	fmt.Printf("Factorial of %d is: %d\n", n, result)
}

func factorialRecursive(n int) int {
	if n <= 0 {
		return 1
	}
	return n * factorialRecursive(n-1)
}
