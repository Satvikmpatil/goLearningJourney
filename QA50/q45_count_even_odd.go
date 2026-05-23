package main

/*
Question 45: Count Even and Odd Numbers in an Array
Objective: Write a program to count even and odd numbers in an array.
Loop through the array and use if-else to separate even and odd.

Example:
Input: [1, 2, 3, 4, 5, 6]
Output: Even: 3, Odd: 3
*/

import "fmt"

func q45CountEvenOdd() {
	arr := []int{1, 2, 3, 4, 5, 6}
	fmt.Println("Array:", arr)

	even := 0
	odd := 0

	for _, num := range arr {
		if num%2 == 0 {
			even++
		} else {
			odd++
		}
	}

	fmt.Printf("Even: %d, Odd: %d\n", even, odd)
}
