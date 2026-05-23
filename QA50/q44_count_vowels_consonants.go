package main

/*
Question 44: Count Vowels and Consonants in a String
Objective: Write a program to count vowels and consonants in a string.
Use a loop to iterate through each character and use conditions to check for vowels.

Example:
Input: "Hello World"
Output: Vowels: 3, Consonants: 7
*/

import (
	"fmt"
	"strings"
)

func q44CountVowelsConsonants() {
	fmt.Println("Enter the string")
	var str string
	fmt.Scan(&str)
	str = strings.ToLower(str)
	var vwl int
	var con int
	for i := 0; i < len(str); i++ {
		char := str[i]
		if char == 'a' || char == 'e' || char == 'i' || char == 'o' || char == 'u' {
			vwl++
		} else if char >= 'a' && char <= 'z' {
			con++
		}
	}
	fmt.Printf("Vowels: %d, Consonants: %d\n", vwl, con)
}
