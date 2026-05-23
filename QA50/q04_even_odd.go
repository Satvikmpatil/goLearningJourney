package main

/*
Question 4: Even or Odd Number Check
Objective: Write a program that reads a single integer from the user and determines
whether it is an Even or an Odd number.

Input: A single line containing one integer.
Output: A single line stating whether the number is "Even" or "Odd".

Example 1 (Even):
Input: 42
Output: Even

Example 2 (Odd):
Input: 17
Output: Odd
*/

import "fmt"

func q04EvenOdd() {
	var num int
	fmt.Println("Enter a number:")
	fmt.Scan(&num)

	if num%2 == 0{
		fmt.Print("Even")
	}else {
		fmt.Print("odd")
	}
}
