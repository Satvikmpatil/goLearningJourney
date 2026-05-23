package main

/*
Question 40: Largest Element in an Array
Objective: Write a program to find the largest element in an array.
Find and return the maximum value.

Example:
Input: [10, 45, 2, 67, 23]
Output: 67
*/

import "fmt"

func q40LargestElement() {
	arr := []int{10, 45, 2, 67, 23}
	fmt.Println("Array:", arr)

	if len(arr) == 0 {
		fmt.Println("Array is empty")
		return
	}

	largest := arr[0]
	for _, num := range arr {
		if num > largest {
			largest = num
		}
	}

	fmt.Println("Largest element:", largest)
}
