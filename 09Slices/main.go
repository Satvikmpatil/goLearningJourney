package main

import (
	"fmt"
	"sort" // sort - package for sorting slices
)

func main() {
	// ===== WHAT IS A SLICE? =====
	// A flexible, dynamic-size view of an array
	// Unlike arrays, slices can GROW and SHRINK

	// ===== CREATING A SLICE =====
	// No size in brackets [] = slice (not array)
	var fruits = []string{"Apple", "Mango", "Banana"}
	//var vegs = [3]string{"potato", "cabbage", "broccoli"} //array
	// ===== APPEND - Add elements =====
	// append(slice, elements...) - adds elements to the end
	// MUST reassign: slice = append(slice, ...)
	fruits = append(fruits, "Orange", "Grapes")
	fmt.Println("After append:", fruits)

	// ===== SLICING - Extract portion =====
	// slice[start:end] - from start to end-1 (end not included)
	// [1:3] means index 1 and 2
	fruits = append([]string{}, fruits[1:3]...) // copy elements 1-2
	fmt.Println("After slicing [1:3]:", fruits)

	// ===== MAKE - Create slice with size =====
	// make([]type, length) - creates slice with specified length
	vegs := make([]int, 3) // creates [0, 0, 0]
	vegs[0] = 31
	vegs[1] = 42
	vegs[2] = 53
	// vegs[4] = 4  // ERROR! Index out of range

	// Can still append beyond initial size
	vegs = append(vegs, 84, 15, 26)
	fmt.Println("Vegetables List:", vegs)

	// ===== SORTING =====
	// sort.Ints() - sorts integers in ascending order
	sort.Ints(vegs)
	fmt.Println("Sorted:", vegs)

	// sort.IntsAreSorted() - checks if slice is sorted
	fmt.Println("Is sorted:", sort.IntsAreSorted(vegs))

	// ===== REMOVE ELEMENT BY INDEX =====
	// Trick: join elements before and after the index
	// slice[:ind] = elements before index
	// slice[ind+1:] = elements after index
	// ... = spread operator (unpacks slice)
	var slice1 = []int{4, 5, 6, 7, 8}
	var ind int = 2 // remove element at index 2 (value: 6)
	slice1 = append(slice1[:ind], slice1[ind+1:]...)
	fmt.Println("After removing index 2:", slice1) // [4, 5, 7, 8]
}
