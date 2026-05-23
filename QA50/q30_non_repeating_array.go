package main

/*
Question 30: Non-Repeating Elements in an Array
Objective: Write a code to find non-repeating elements in an array.
Find and return elements that occur only once.

Example:
Input: [4, 5, 4, 3, 6, 3, 7]
Output: [5, 6, 7]
*/

import "fmt"

func q30NonRepeatingArray() {
	arr := []int{1, 2, 3, 4, 2}
	feq := make(map[int]int)
	var order []int
	for _, ch := range arr {
		feq[ch]++
	}
	for ch, count := range feq {
		if count == 1 {
			order = append(order, ch)
		}
	}
	fmt.Printf("The array: %v\n", order)
}
