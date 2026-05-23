package main

/*
Question 18: Vowel Checker (All Five Vowels)
Objective: Write a program that reads a single word (string) from the user and checks if the word
contains all five vowels (A, E, I, O, and U), regardless of case (i.e., 'a' and 'A' count as 'A').

Input: A single line containing a word (string).
Output: A single line stating whether the word "Contains all five vowels" or "Does not contain all five vowels".

Example 1 (Contains):
Input: Education
Output: Contains all five vowels

Example 2 (Does Not Contain):
Input: Programming
Output: Does not contain all five vowels
*/

import (
	"fmt"
	"strings"
)

func q18VowelChecker() {
	var word string
	fmt.Println("Enter the word")
	fmt.Scan(&word)
	word = strings.ToLower(word)
	var vow = []rune{'a', 'e', 'i', 'o', 'u'}
	allVowelsPresent := true
	for i := 0; i < len(vow); i++ {
		if !strings.ContainsRune(word, vow[i]) {
			allVowelsPresent = false
			break
		}
	}
	if allVowelsPresent {
		fmt.Println("Contains all five vowels")
	} else {
		fmt.Println("Does not contain all five vowels")
	}
}
