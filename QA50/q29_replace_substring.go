package main

/*
Question 29: Replace a Substring in a String
Objective: Write a code to replace a substring in a string.
Replace all occurrences of a specific substring with a new one.

Example:
Input: "hello world", replace "world" with "Python"
Output: "hello Python"
*/

import (
	"fmt"
	"strings"
)

func q29ReplaceSubstring() {
	str := "hello world"
	oldSub := "world"
	newSub := "Python"

	fmt.Println("Original string:", str)
	fmt.Printf("Replacing '%s' with '%s'\n", oldSub, newSub)

	result := strings.Replace(str, oldSub, newSub, -1)
	fmt.Println("Result:", result)
}
