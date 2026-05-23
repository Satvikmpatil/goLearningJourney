package main

/*
Question 28: Non-Repeating Characters in a String
Objective: Write a code to find non-repeating characters in a string.
Find characters that appear only once in the given string.

Example:
Input: "swiss"
Output: 'w', 'i'
*/

import "fmt"

func q28NonRepeatingChars() {
	var str string
	fmt.Println("Enter the string")
	fmt.Scan(&str)
	feq := make(map[rune]int)
	var order []rune
	for _,ch := range str{
		if feq[ch]==0{
			order = append(order, ch)
		}
		feq[ch]++
	}
	for _,ch := range order{
		if feq[ch] == 1{
			fmt.Printf("'%c'\n", ch)
		}
	}
	
	
}
