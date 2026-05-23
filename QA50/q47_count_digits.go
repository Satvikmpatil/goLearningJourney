package main

/*
Question 47: Count the Number of Digits in a Number
Objective: Write a program to count the number of digits in a number.
Use a loop to divide the number by 10 repeatedly and count iterations.

Example:
Input: 12345
Output: 5 digits
*/

import "fmt"

func q47CountDigits() {
	var num int
	fmt.Println("Enter a number:")
	fmt.Scan(&num)

	if num < 0 {
		num = -num
	}

	if num == 0 {
		fmt.Println("1 digit")
		return
	}

	count := 0
	temp := num
	for temp > 0 {
		count++
		temp /= 10
	}

	fmt.Printf("%d digits\n", count)
}
