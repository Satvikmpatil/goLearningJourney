package main

/*
Question 50: Maximum and Minimum Element in an Array
Objective: Write a program to find the maximum and minimum element in an array.
Use a loop to compare elements and update max and min values.

Example:
Input: [12, 4, 19, 33, 7]
Output: Max: 33, Min: 4
*/

import "fmt"

func q50MaxMinArray() {
	arr := []int{12, 4, 19, 33, 7}
	fmt.Println("Array:", arr)

	if len(arr) == 0 {
		fmt.Println("Array is empty")
		return
	}

	max := arr[0]
	min := arr[0]

	for _, num := range arr {
		if num > max {
			max = num
		}
		if num < min {
			min = num
		}
	}

	fmt.Printf("Max: %d, Min: %d\n", max, min)
}
