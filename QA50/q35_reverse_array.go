package main

/*
Question 35: Reverse an Array
Objective: Write a code to reverse the elements of an array.
Reverse the order of elements in an array.

Example:
Input: [1, 2, 3, 4, 5]
Output: [5, 4, 3, 2, 1]
*/

import "fmt"

func q35ReverseArray() {
	arr := []int{1, 2, 3, 4, 5}
	fmt.Println("Original array:", arr)

	reverseArray(arr)
	fmt.Println("Reversed array:", arr)
}

func reverseArray(arr []int) {
	n := len(arr)
	for i := 0; i < n/2; i++ {
		arr[i], arr[n-1-i] = arr[n-1-i], arr[i]
	}
}
