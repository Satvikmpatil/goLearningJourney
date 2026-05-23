package main

/*
Question 7: Multiplication Table of 4
Objective: Write a program to print the multiplication table of the number 4 up to 10
(i.e., 4 x 1 to 4 x 10).

Input: None. The number 4 is fixed in the logic.
Output: 10 lines, each showing one step of the multiplication (e.g., 4 x 1 = 4).

Example Output:
4 x 1 = 4
4 x 2 = 8
...
4 x 10 = 40
*/

import "fmt"

func q07MultiplicationTable4() {
	fmt.Println("Multiplication Table of 4:")
	for i := 1; i <= 10; i++ {
		fmt.Printf("4 x %v = %v\n", i, 4*i)
	}
}
