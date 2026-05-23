package main

/*
Question 48: Sum of Elements in an Array
Objective: Write a program to find the sum of elements in an array.
Use a loop to add each element to a running total.

Example:
Input: [1, 2, 3, 4, 5]
Output: 15
*/

import "fmt"

func q48SumArrayElements() {
	arr := []int{1, 2, 3, 4, 5}
	fmt.Println("Array:", arr)

	sum := 0
	for _, num := range arr {
		sum += num
	}

	fmt.Println("Sum of elements:", sum)
}
