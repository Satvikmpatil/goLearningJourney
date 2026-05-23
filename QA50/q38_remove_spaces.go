package main

/*
Question 38: Remove Spaces from a String
Objective: Write a code to remove spaces from a string.
Remove all whitespace characters.

Example:
Input: "This is a test string"
Output: "Thisisateststring"
*/

import (
	"fmt"
	"strings"
)

func q38RemoveSpaces() {
	str := "Hello i am satvik"
	result := strings.ReplaceAll(str, " ", "")
	fmt.Println(result)
}
