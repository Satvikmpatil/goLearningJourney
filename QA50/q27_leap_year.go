package main

/*
Question 27: Leap Year Checker
Objective: Write code to check whether a given year is a Leap Year or not.
A leap year is divisible by 4, but not by 100, unless also divisible by 400.

Examples:
2020 → Leap Year
1900 → Not a Leap Year
2000 → Leap Year
*/

import "fmt"

func q27LeapYear() {
	var year int
	fmt.Println("Enter a year:")
	fmt.Scan(&year)

	if isLeapYear(year) {
		fmt.Printf("%d is a Leap Year\n", year)
	} else {
		fmt.Printf("%d is Not a Leap Year\n", year)
	}
}

func isLeapYear(year int) bool {
	if year%400 == 0 {
		return true
	}
	if year%100 == 0 {
		return false
	}
	if year%4 == 0 {
		return true
	}
	return false
}
