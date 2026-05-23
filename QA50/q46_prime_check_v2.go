package main

/*
Question 46: Prime Number Check (v2)
Objective: Write a program to check if a number is prime or not.
Use a loop to check divisibility. A prime number is divisible only by 1 and itself.

Example:
Input: 7
Output: 7 is a prime number
*/

import "fmt"

func q46PrimeCheckV2() {
	var n int
	fmt.Println("Enter a number:")
	fmt.Scan(&n)

	if isPrimeQ46(n) {
		fmt.Printf("%d is a prime number\n", n)
	} else {
		fmt.Printf("%d is not a prime number\n", n)
	}
}

func isPrimeQ46(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}
