package main

/*
Question 43: Fibonacci Series Using Recursion
Objective: Write a code to find Fibonacci series using recursion.
Generate the first n terms of the Fibonacci sequence.

Example:
Input: 10
Output: [0, 1, 1, 2, 3, 5, 8, 13, 21, 34]
*/

import "fmt"

func q43FibonacciSeriesRecursion() {
	var n int
	fmt.Println("Enter number of terms:")
	fmt.Scan(&n)

	fmt.Print("Fibonacci series: [")
	for i := 0; i < n; i++ {
		fmt.Print(fibRecursive(i))
		if i < n-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println("]")
}

func fibRecursive(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	return fibRecursive(n-1) + fibRecursive(n-2)
}
