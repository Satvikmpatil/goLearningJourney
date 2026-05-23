package main

/*
Question 21: Reverse a Number
Objective: Write a program that reads an integer from the user and prints the number with its digits reversed.

Input: A single line containing an integer N.
Output: A single line containing the reversed integer.

Example:
Input: 908701
Output: 107809
*/

import "fmt"

func q21ReverseNumber() {
	var num int
	fmt.Println("Enter an integer:")
	fmt.Scan(&num)

	reversed := 0
	original := num
	if num < 0 {
		num = -num
	}

	for num > 0 {
		digit := num % 10
		reversed = reversed*10 + digit
		num /= 10
	}

	if original < 0 {
		reversed = -reversed
	}

	fmt.Println("Reversed number:", reversed)
}
