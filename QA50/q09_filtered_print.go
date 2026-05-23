package main

/*
Question 9: Filtered Number Print (Divisibility)
Objective: Write a program to print all the numbers from 1 to 50 that are NOT divisible
by 2 and are NOT divisible by 3.

Input: None. The range is fixed from 1 to 50.
Output: All numbers from 1 to 50 that do not have 2 or 3 as a factor, each printed on a new line.

Example Output:
1
5
7
11
...
*/

import "fmt"

func q09FilteredPrint() {
	fmt.Println("Numbers from 1 to 50 NOT divisible by 2 or 3:")
	for i := 1 ; i <= 50 ; i++{
		if i%2 != 0 && i%3 != 0{
			fmt.Println(i)
		}
	} 
}
