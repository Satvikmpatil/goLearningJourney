package main

/*
Question 34: Smallest Element in an Array
Objective: Write a code to print the smallest element of the array.
Find and return the minimum value in an array.

Example:
Input: [5, 3, 8, 1, 9, 4]
Output: 1
*/

import "fmt"

func q34SmallestElement() {
	arr := []int{5, 3, 8, 1, 9, 4}
	fmt.Println("Array:", arr)

	if len(arr) == 0 {
		fmt.Println("Array is empty")
		return
	}

	smallest := arr[0]
	for _, num := range arr {
		if num < smallest {
			smallest = num
		}
	}

	fmt.Println("Smallest element:", smallest)
}
