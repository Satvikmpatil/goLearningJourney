package main

/*
Question 6: Printing Numbers within a Range
Objective: Write a program that reads two integers, N and M (where N < M), from the user
and then prints all the numbers starting from N up to and including M.

Input: Two lines. The first line is the starting number (N), and the second line is the ending number (M).
Output: All numbers from N to M, each printed on a new line.

Example:
Input:
N = 5
M = 9
Output:
5
6
7
8
9
*/

import "fmt"

func q06PrintRange() {
	var n, m int
	fmt.Println("Enter starting number (N):")
	fmt.Scan(&n)
	fmt.Println("Enter ending number (M):")
	fmt.Scan(&m)

	for i:=n ; i<m;i++{
		fmt.Println(i)
	}

	for n <= m {
		fmt.Println(n)
		n++
	}
}
