package main

/*
Question 13: Fibonacci Series Print (Iterative)
Objective: Write a program that reads a positive integer K and prints the first K terms
of the Fibonacci series. (The series starts with 0 and 1, and each subsequent term
is the sum of the previous two: 0, 1, 1, 2, 3, 5, 8, ...)

Input: A single line containing the number of terms to print (K).
Output: The first K terms of the Fibonacci series, printed on a single line separated by spaces.

Example:
Input: K = 8
Output: 0 1 1 2 3 5 8 13
*/

import "fmt"

func q13FibonacciIterative() {
	var k int
	fmt.Println("Enter number of terms (K):")
	fmt.Scan(&k)

	if k <= 0 {
		fmt.Println("Please enter a positive integer.")
		return
	}

	fmt.Print("Fibonacci series: ")
	a,b:=0,1
	for i :=0;i<k;i++{
		fmt.Print(a , " ")
		a , b = b ,a+b
	}
}
