package main

/*
Question 33: Palindrome Check
Objective: Write code to check whether a string is a palindrome.
A palindrome reads the same forward and backward.

Examples:
"racecar" → Palindrome
"hello" → Not a Palindrome
*/

import (
	"fmt"
	"strings"
)

func q33PalindromeCheck() {
	var str string
	fmt.Println("Enter a string:")
	fmt.Scan(&str)

	if checkPalindrome(str) {
		fmt.Println("Palindrome")
	} else {
		fmt.Println("Not a Palindrome")
	}
}

func checkPalindrome(s string) bool {
	s = strings.ToLower(s)
	n := len(s)
	for i := 0; i < n/2; i++ {
		if s[i] != s[n-1-i] {
			return false
		}
	}
	return true
}
