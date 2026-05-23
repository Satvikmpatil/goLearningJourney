package main

/*
Question 17: Reverse a String
Objective: Write a program that reads a string from the user and prints the reversed version of that string.

Input: A single line containing a word or phrase (a string).
Output: A single line containing the input string in reverse order.

Example:
Input: Coding
Output: gnidoC
*/

import "fmt"

func q17ReverseString() {
	var str string
	fmt.Println("Enter a string:")
	fmt.Scan(&str)

	reversed := reverseString(str)
	fmt.Println("Reversed:", reversed)
}

func reverseString(str string)string{
	rev := []rune(str)
	n := len(rev)
	for i := 0 ; i < n/2;i++{
		rev[i] , rev[n-1-i] = rev[n-1-i], rev[i]
	}
	return string(rev)
}
