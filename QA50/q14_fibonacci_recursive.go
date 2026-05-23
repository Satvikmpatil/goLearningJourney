package main

/*
Question 14: Fibonacci Series (Using Recursion)
Objective: Write a function that calculates the N-th term of the Fibonacci series using recursion.
Read an integer N from the user and print the value of the N-th Fibonacci term.

Input: A single line containing the term number to find (N).
Output: A single line containing the N-th term of the Fibonacci series.

Example:
Input: N = 7
Output: 8 (The 7th term in the series 0, 1, 1, 2, 3, 5, 8 is 8)
*/

import "fmt"

func q14FibonacciRecursive() {
	var n int
	fmt.Println("Enter term number (N):")
	fmt.Scan(&n)

	if n <= 0 {
		fmt.Println("Please enter a positive integer.")
		return
	}

	result := fibonacciRecursive(n - 1) // 0-indexed
	fmt.Printf("The %dth Fibonacci term is: %d\n", n, result)
}

func fibonacciRecursive(i int)(int){
	if i<0{
		return 0
	}
	if i==1{
		return 1
	}
	return fibonacciRecursive(i-1)+factorialRecursive(i-2)
}
