package main

/*
Question 12: Print Prime Numbers in a Range
Objective: Write a program that reads two positive integers, N and M (N < M),
and prints all the prime numbers that fall within this range (inclusive).

Input: Two lines. The first line is the starting number (N), and the second line is the ending number (M).
Output: All prime numbers from N to M, each printed on a new line.

Example:
Input:
N = 10
M = 20
Output:
11
13
17
19
*/

import "fmt"

func q12PrimesInRange()  {
	fmt.Println("Enter the range")
	var n int
	var m int
	fmt.Scan(&n)
	fmt.Scan(&m)
	for i:= n ;i<m;i++{
		if prime(i){
			fmt.Println(i)
		}
	}
}

func prime(a int) bool{
	if(a<3){
		return false
	}
	if(a%2 ==0 || a%3==0){
		return false
	}
	for i:= 5 ; i < a/2 ; i++ {
		if a%i ==0{
			return false
		}
	}
	return true
}
