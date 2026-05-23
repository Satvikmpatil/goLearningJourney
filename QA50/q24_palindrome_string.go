package main

/*
Question 24: String Palindrome Checker
Objective: Write a program that reads a string from the user and checks if it is a palindrome.

Input: A single line containing a string.
Output: A single line stating whether the string is "Palindrome" or "Not Palindrome".

Example 1 (Palindrome):
Input: madam
Output: Palindrome

Example 2 (Not Palindrome):
Input: hello
Output: Not Palindrome
*/

import (
	"fmt"
	"strings"
)

func q24PalindromeString() {
	var str string
	fmt.Println("Enter a string:")
	fmt.Scan(&str)

	if isPalindromeString(str) {
		fmt.Println("Palindrome")
	} else {
		fmt.Println("Not Palindrome")
	}
}

func isPalindromeString(str string)(bool){
	str = strings.ToLower(str)
	n := len(str)
	for i:=0; i<n/2 ;i++{
		if str[i] != str[n-i-1]{
			return false
		}
	}
	return true
}
