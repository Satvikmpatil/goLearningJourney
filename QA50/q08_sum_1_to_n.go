package main

/*
Question 8: Sum of Numbers from 1 to N
Objective: Write a program that reads a single positive integer N from the user
and calculates the sum of all integers from 1 to N (inclusive).

Input: A single line containing a positive integer N.
Output: A single line containing the calculated sum.

Example:
Input: N = 5
Output: 15 (Since 1+2+3+4+5 = 15)
*/

import "fmt"

func q08Sum1ToN() {
	var n int
	fmt.Println("Enter a positive integer N:")
	fmt.Scan(&n)

	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}

	fmt.Println("Sum from 1 to", n, "is:", sum)
}
