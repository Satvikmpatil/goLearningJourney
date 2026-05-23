package main

/*
Question 37: Replace a Substring in a String (v2)
Objective: Write a code to replace a substring in a string.
Replace specific substring with another value.

Example:
Input: "I love programming in Python!"
Replace "Python" with "Java"
Output: "I love programming in Java!"
*/

import (
	"fmt"
	"strings"
)

func q37ReplaceSubstringV2() {
	str := "I love programming in Python!"
	oldSub := "Python"
	newSub := "Java"

	fmt.Println("Original string:", str)
	fmt.Printf("Replacing '%s' with '%s'\n", oldSub, newSub)

	result := strings.Replace(str, oldSub, newSub, -1)
	fmt.Println("Result:", result)
}
