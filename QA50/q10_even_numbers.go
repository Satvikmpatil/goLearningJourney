package main

/*
Question 10: Printing Even Numbers
Objective: Write a program to print all the even numbers from 1 to 100.

Input: None. The range is fixed from 1 to 100.
Output: All even numbers between 1 and 100 (inclusive), each printed on a new line.

Example Output:
2
4
6
...
100
*/

import "fmt"

func q10EvenNumbers() {
	fmt.Println("Even numbers from 1 to 100:")
	for i := 2; i <= 100; i += 2 {
		fmt.Println(i)
	}
}
