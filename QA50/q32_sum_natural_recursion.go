package main

/*
Question 32: Sum of Natural Numbers Using Recursion
Objective: Write a program to find the sum of natural numbers using recursion.
Calculate the sum from 1 to n using recursion.

Example:
Input: 5
Output: 15 (1+2+3+4+5)
*/

import "fmt"

func q32SumNaturalRecursion() {
	var n int
	fmt.Println("Enter a positive integer:")
	fmt.Scan(&n)

	result := sumNaturalRecursive(n)
	fmt.Printf("Sum of natural numbers from 1 to %d is: %d\n", n, result)
}

func sumNaturalRecursive(n int) int {
	if n <= 0 {
		return 0
	}
	return n + sumNaturalRecursive(n-1)
}
