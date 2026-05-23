package main

/*
Question 15: Sum and Count of Primes (1 to 10)
Objective: Write a program to find all prime numbers between 1 and 10 (inclusive).
Then, calculate and print their total sum and the total count of how many prime numbers were found.

Input: None. The range is fixed from 1 to 10.
Output: Two lines. The first line is the "Sum" of the primes, and the second line is the "Count" of the primes.

Example:
Output:
Sum: 17 (2 + 3 + 5 + 7)
Count: 4
*/

import "fmt"

func q15SumCountPrimes() {
	sum := 0
	count := 0

	fmt.Println("Prime numbers from 1 to 10:")
	for i := 1; i <= 10; i++ {
		if isPrimeQ15(i) {
			fmt.Println(i)
			sum += i
			count++
		}
	}

	fmt.Println("Sum:", sum)
	fmt.Println("Count:", count)
}

func isPrimeQ15(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}
