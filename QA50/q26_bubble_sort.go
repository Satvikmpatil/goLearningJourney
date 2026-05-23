package main

/*
Question 26: Bubble Sort
Objective: Write a code for Bubble Sort.
Bubble Sort is a simple sorting algorithm that repeatedly steps through the list,
compares adjacent elements, and swaps them if they are in the wrong order.
The process continues until the list is sorted.

Example:
Input: [5, 3, 8, 4, 2]
Output after sorting: [2, 3, 4, 5, 8]
*/

import "fmt"

func q26BubbleSort() {
	arr := []int{5, 3, 8, 4, 2}
	fmt.Println("Original array:", arr)

	bubbleSort(arr)
	fmt.Println("Sorted array:", arr)
}

func bubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}
