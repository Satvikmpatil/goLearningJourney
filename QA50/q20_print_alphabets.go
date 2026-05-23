package main

/*
Question 20: Print Alphabets (A-Z and a-z)
Objective: Write a program that uses loops to print all the lowercase alphabets (a to z)
and then all the uppercase alphabets (A to Z), using their character properties.

Input: None.
Output: Two lines. The first line should contain all lowercase letters (a to z) separated by spaces.
        The second line should contain all uppercase letters (A to Z) separated by spaces.

Example:
Output:
a b c d e f g h i j k l m n o p q r s t u v w x y z
A B C D E F G H I J K L M N O P Q R S T U V W X Y Z
*/

import "fmt"

func q20PrintAlphabets() {
	fmt.Print("Lowercase: ")
	for ch := 'a'; ch <= 'z'; ch++ {
		fmt.Printf("%c", ch)
		if ch < 'z' {
			fmt.Print(" ")
		}
	}
	fmt.Println()

	fmt.Print("Uppercase: ")
	for ch := 'A'; ch <= 'Z'; ch++ {
		fmt.Printf("%c", ch)
		if ch < 'Z' {
			fmt.Print(" ")
		}
	}
	fmt.Println()
}
