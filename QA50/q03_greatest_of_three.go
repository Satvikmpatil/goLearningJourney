package main

/*
Question 3: Greatest of Three Numbers
Objective: Write a program that reads three distinct integer numbers from the user
and determines which one is the greatest.

Input: Three lines, each containing a single integer.
Output: A single line stating the greatest number.

Example:
Input:
45
98
23
Output:
The greatest number is 98.
*/

import "fmt"

func q03GreatestOfThree() {
	var a, b, c int
	fmt.Println("Enter first number:")
	fmt.Scan(&a)
	fmt.Println("Enter second number:")
	fmt.Scan(&b)
	fmt.Println("Enter third number:")
	fmt.Scan(&c)

	gat := a
	if b > gat {
		gat = b
	}
	if c > gat {
		gat = c
	}
	fmt.Println("Greatest :",gat)
}
