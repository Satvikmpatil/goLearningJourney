package main

/*
Question 23: Anagram Checker
Objective: Write a program that reads two strings and checks if they are anagrams of each other
(i.e., they contain the same characters with the same frequency).

Input: Two lines, each containing a string.
Output: A single line stating whether the strings are "Anagrams" or "Not Anagrams".

Example:
Input:
listen
silent
Output: Anagrams
*/

import (
	"fmt"
	"strings"
)

func q23AnagramChecker() {
	var str1, str2 string
	fmt.Println("Enter first string:")
	fmt.Scan(&str1)
	fmt.Println("Enter second string:")
	fmt.Scan(&str2)

	if areAnagrams(str1, str2) {
		fmt.Println("Anagrams")
	} else {
		fmt.Println("Not Anagrams")
	}
}

func areAnagrams(s1, s2 string) bool {
	s1 = strings.ToLower(s1)
	s2 = strings.ToLower(s2)

	if len(s1) != len(s2) {
		return false
	}

	charCount := make(map[rune]int)

	for _, char := range s1 {
		charCount[char]++
	}
	for _, char := range s2 {
		charCount[char]--
		if charCount[char] < 0 {
			return false
		}
	}

	return true
}
