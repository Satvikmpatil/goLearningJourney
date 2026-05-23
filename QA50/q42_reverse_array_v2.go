package main

/*
Question 42: Reverse an Array (v2)
Objective: Write a program to reverse an array.
Swap elements from front to back to reverse the array.

Example:
Input: [1, 2, 3, 4, 5]
Output: [5, 4, 3, 2, 1]
*/

import "fmt"

func q42ReverseArrayV2() {
	arr := []int{1, 2, 3, 4, 5}
	fmt.Println("Original array:", arr)

	reversed := make([]int, len(arr))
	for i, j := 0, len(arr)-1; j >= 0; i, j = i+1, j-1 {
		reversed[i] = arr[j]
	}

	fmt.Println("Reversed array:", reversed)
}
