package main

/*
Question 49: Convert Lowercase to Uppercase (Without Built-in Methods)
Objective: Write a program to convert lowercase letters to uppercase in a string
without using built-in methods. Use ASCII values and loop through each character.

Example:
Input: "hello"
Output: "HELLO"
*/

import "fmt"

func q49LowercaseToUppercase() {
	var str string
	fmt.Println("Enter a string (lowercase):")
	fmt.Scan(&str)

	result := make([]byte, len(str))
	for i := 0; i < len(str); i++ {
		ch := str[i]
		if ch >= 'a' && ch <= 'z' {
			result[i] = ch - 32 // ASCII difference between lowercase and uppercase
		} else {
			result[i] = ch
		}
	}

	fmt.Println("Uppercase:", string(result))
}
