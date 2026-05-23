package main

/*
Question 19: ASCII Value Printer
Objective: Write a program that reads a single character from the user and prints its corresponding
ASCII (American Standard Code for Information Interchange) integer value.

Input: A single line containing one character (e.g., 'A', 'a', '7', '$').
Output: A single line containing the ASCII number of the input character.

Example:
Input: D
Output: 68
*/

import "fmt"

func q19ASCIIValue() {
	var char string
	fmt.Println("Enter a character:")
	fmt.Scan(&char)

	if len(char) > 0 {
		asciiValue := int(char[0])
		fmt.Printf("ASCII value of '%c' is: %d\n", char[0], asciiValue)
	} else {
		fmt.Println("No character entered.")
	}
}
