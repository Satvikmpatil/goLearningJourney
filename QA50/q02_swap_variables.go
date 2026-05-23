package main

import "fmt"

/*
Question 2: Swap Two Variables (Without a Third Variable)
Objective: Write a program that reads two integer variables, swaps their values without using
a third temporary variable, and then prints the new values of the two variables.

Input: Two lines, each containing a single integer (the initial values of A and B).
Output: Two lines. The first line should be the new value of A, and the second line should be the new value of B.

Example:
Input:
A = 10
B = 20
Output:
20 (New A)
10 (New B)
*/


func q02SwapVariables(){
	fmt.Println("Enter the first num")
	var a, b int
	fmt.Scan(&a)
	fmt.Println("Enter the second num")
	fmt.Scan(&b)
	a = a+b
	b = a-b
	a = a-b
	fmt.Printf("a:%v \nb:%v",a,b)
}
