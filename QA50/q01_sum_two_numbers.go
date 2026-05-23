package main

/*
Question 1: Sum of Two Numbers
Objective: Write a program that reads two integer numbers from the user and prints their sum.

Input: Two lines, each containing a single integer.
Output: A single line containing the calculated sum of the two integers.

Example:
Input:
15
13
Output:
28
*/

// import "fmt"

// func q01SumTwoNumbers() {
// 	var a, b int
// 	fmt.Println("Enter first number:")
// 	fmt.Scan(&a)
// 	fmt.Println("Enter second number:")
// 	fmt.Scan(&b)

// 	sum := a + b
// 	fmt.Println("Sum:", sum)
// }

import "fmt"

func q01SumTwoNumbers(){
	var a, b int
	fmt.Println("Enter the first number:")
	fmt.Scan(&a)
	fmt.Println("Enter the second number:")
	fmt.Scan(&b)
	sum := a+b
	fmt.Println("Sum:",sum)
}
