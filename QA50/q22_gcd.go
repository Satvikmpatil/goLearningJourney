package main

/*
Question 22: Greatest Common Divisor (GCD) of Two Numbers
Objective: Write a program that reads two positive integers, A and B, from the user
and calculates their Greatest Common Divisor (GCD).

Input: Two lines, each containing a positive integer (A and B).
Output: A single line containing the calculated GCD of the two numbers.

Example:
Input:
A = 48
B = 60
Output: 12 (Since GCD(48, 60) = 12)
*/

import "fmt"

func q22GCD() {
	var a, b int
	fmt.Println("Enter first number (A):")
	fmt.Scan(&a)
	fmt.Println("Enter second number (B):")
	fmt.Scan(&b)

	result := gcd(a, b)
	fmt.Printf("GCD of %d and %d is: %d\n", a, b, result)
}

func gcd(a, b int) int {
	for b!= 0{
		a,b = b, a%b
	}
	return a
}
