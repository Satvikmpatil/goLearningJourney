package main

import "fmt"

/*
Question 11: Prime Number Check
Objective: Write a program that reads a single positive integer N from the user
and checks if it is a prime number. (A prime number is a natural number greater
than 1 that is not a product of two smaller natural numbers.)

Input: A single line containing a positive integer N.
Output: A single line stating whether the number is "Prime" or "Not Prime".

Example 1 (Prime):
Input: 13
Output: Prime

Example 2 (Not Prime):
Input: 15
Output: Not Prime
*/


func q11PrimeCheck(){
	fmt.Println("Enter the number")
	var a int
	fmt.Scan(&a)
	fmt.Println(Prime(a))
}

func Prime(a int) bool{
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
