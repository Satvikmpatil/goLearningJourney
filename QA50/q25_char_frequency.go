package main

/*
Question 25: Character Frequency Counter
Objective: Write a program that reads a string from the user and calculates the frequency (count)
of every character present in the string.

Input: A single line containing a string (e.g., hello).
Output: Each unique character found in the string, followed by its frequency,
        with each character/frequency pair on a new line.

Example:
Input: hello
Output:
h: 1
e: 1
l: 2
o: 1
*/

import "fmt"

func q25CharFrequency() {
	var str string
	fmt.Println("Enter a string:")
	fmt.Scan(&str)

	feq := make(map[rune]int)
	var order []rune

	for _,ch := range str{
		if feq[ch]==0{
			order = append(order,ch)
		}
		feq[ch]++
	}

	for _,ch := range order{
		fmt.Printf("%c: %d\n", ch, feq[ch])
	}

}
