package main

/*
Question 16: Marriage Eligibility Checker
Objective: Write a program that determines if a person is eligible for marriage based on their gender and age.
- Male (M/m): Must be 21 years of age or older.
- Female (F/f): Must be 18 years of age or older.

Input: Two lines. The first line is the gender (a single character: 'M', 'm', 'F', or 'f').
       The second line is the age (an integer).
Output: A single line stating either "Eligible for Marriage" or "Not Eligible for Marriage".

Example 1 (Eligible Male):
Input:
M
25
Output: Eligible for Marriage

Example 2 (Not Eligible Female):
Input:
f
17
Output: Not Eligible for Marriage
*/

import (
	"fmt"

)

func q16MarriageEligibility() {
	var gender string
	var age int

	fmt.Println("Enter gender (M/F):")
	fmt.Scan(&gender)
	fmt.Println("Enter age:")
	fmt.Scan(&age)

	eligible := false
	if gender == "M" || gender == "m" {
		if age >= 21 {
			eligible = true
		}
	} else if gender == "F" || gender == "f" {
		if age >= 18 {
			eligible = true
		}
	} else {
		fmt.Println("Invalid gender input.")
		return
	}

	if eligible {
		fmt.Println("Eligible for Marriage")
	} else {
		fmt.Println("Not Eligible for Marriage")
	}
}
