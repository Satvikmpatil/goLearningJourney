package main

/*
Question 36: Sort Elements of an Array
Objective: Write a code to sort the elements of an array in ascending order.

Example:
Input: [52, 3, 19, 7, 88, 12, 45, 23, 100, 6, 0, 47]
Output: [0, 3, 6, 7, 12, 19, 23, 45, 47, 52, 88, 100]
*/

import (
	"fmt"
	"sort"
)

func q36SortArray() {
	arr := []int{52, 3, 19, 7, 88, 12, 45, 23, 100, 6, 0, 47}
	fmt.Println("Original array:", arr)

	sort.Ints(arr)
	fmt.Println("Sorted array:", arr)
}
