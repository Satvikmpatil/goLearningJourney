package main

/*
Question 39: Sum of Digits of a Number
Objective: Write a program to find the sum of digits of a number.
Extract each digit and sum them.

Example:
Input: 12345 → 1 + 2 + 3 + 4 + 5 = 15
Output: 15
*/

import "fmt"

func q39SumOfDigits() {
	var num int
	fmt.Println("Enter a number:")
	fmt.Scan(&num)

	if num < 0 {
		num = -num
	}

	original := num
	sum := 0
	for num > 0 {
		digit := num % 10
		sum += digit
		num /= 10
	}

	fmt.Printf("Sum of digits of %d is: %d\n", original, sum)
}
