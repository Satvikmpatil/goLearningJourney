package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Go Learning Journey - 50 Questions ===")
	fmt.Println()
	fmt.Println("Select a question to run (1-50):")
	fmt.Println("1.  Sum of Two Numbers")
	fmt.Println("2.  Swap Two Variables")
	fmt.Println("3.  Greatest of Three Numbers")
	fmt.Println("4.  Even or Odd Check")
	fmt.Println("5.  Type Conversion")
	fmt.Println("6.  Print Numbers in Range")
	fmt.Println("7.  Multiplication Table of 4")
	fmt.Println("8.  Sum 1 to N")
	fmt.Println("9.  Filtered Print (Not divisible by 2 or 3)")
	fmt.Println("10. Even Numbers 1-100")
	fmt.Println("11. Prime Number Check")
	fmt.Println("12. Prime Numbers in Range")
	fmt.Println("13. Fibonacci (Iterative)")
	fmt.Println("14. Fibonacci (Recursive)")
	fmt.Println("15. Sum and Count Primes 1-10")
	fmt.Println("16. Marriage Eligibility")
	fmt.Println("17. Reverse String")
	fmt.Println("18. Vowel Checker (All Five)")
	fmt.Println("19. ASCII Value")
	fmt.Println("20. Print Alphabets")
	fmt.Println("21. Reverse Number")
	fmt.Println("22. GCD")
	fmt.Println("23. Anagram Checker")
	fmt.Println("24. Palindrome String")
	fmt.Println("25. Character Frequency")
	fmt.Println("26. Bubble Sort")
	fmt.Println("27. Leap Year")
	fmt.Println("28. Non-Repeating Chars")
	fmt.Println("29. Replace Substring")
	fmt.Println("30. Non-Repeating Array Elements")
	fmt.Println("31. Factorial")
	fmt.Println("32. Sum Natural Numbers (Recursion)")
	fmt.Println("33. Palindrome Check")
	fmt.Println("34. Smallest Element")
	fmt.Println("35. Reverse Array")
	fmt.Println("36. Sort Array")
	fmt.Println("37. Replace Substring v2")
	fmt.Println("38. Remove Spaces")
	fmt.Println("39. Sum of Digits")
	fmt.Println("40. Largest Element")
	fmt.Println("41. Factorial (Recursion)")
	fmt.Println("42. Reverse Array v2")
	fmt.Println("43. Fibonacci Series (Recursion)")
	fmt.Println("44. Count Vowels & Consonants")
	fmt.Println("45. Count Even & Odd")
	fmt.Println("46. Prime Check v2")
	fmt.Println("47. Count Digits")
	fmt.Println("48. Sum Array Elements")
	fmt.Println("49. Lowercase to Uppercase")
	fmt.Println("50. Max & Min in Array")
	fmt.Println()

	var choice int
	fmt.Print("Enter your choice: ")
	fmt.Scan(&choice)
	fmt.Println()

	switch choice {
	case 1:
		q01SumTwoNumbers()
	case 2:
		q02SwapVariables()
	case 3:
		q03GreatestOfThree()
	case 4:
		q04EvenOdd()
	case 5:
		q05TypeConversion()
	case 6:
		q06PrintRange()
	case 7:
		q07MultiplicationTable4()
	case 8:
		q08Sum1ToN()
	case 9:
		q09FilteredPrint()
	case 10:
		q10EvenNumbers()
	case 11:
		q11PrimeCheck()
	case 12:
		q12PrimesInRange()
	case 13:
		q13FibonacciIterative()
	case 14:
		q14FibonacciRecursive()
	case 15:
		q15SumCountPrimes()
	case 16:
		q16MarriageEligibility()
	case 17:
		q17ReverseString()
	case 18:
		q18VowelChecker()
	case 19:
		q19ASCIIValue()
	case 20:
		q20PrintAlphabets()
	case 21:
		q21ReverseNumber()
	case 22:
		q22GCD()
	case 23:
		q23AnagramChecker()
	case 24:
		q24PalindromeString()
	case 25:
		q25CharFrequency()
	case 26:
		q26BubbleSort()
	case 27:
		q27LeapYear()
	case 28:
		q28NonRepeatingChars()
	case 29:
		q29ReplaceSubstring()
	case 30:
		q30NonRepeatingArray()
	case 31:
		q31Factorial()
	case 32:
		q32SumNaturalRecursion()
	case 33:
		q33PalindromeCheck()
	case 34:
		q34SmallestElement()
	case 35:
		q35ReverseArray()
	case 36:
		q36SortArray()
	case 37:
		q37ReplaceSubstringV2()
	case 38:
		q38RemoveSpaces()
	case 39:
		q39SumOfDigits()
	case 40:
		q40LargestElement()
	case 41:
		q41FactorialRecursion()
	case 42:
		q42ReverseArrayV2()
	case 43:
		q43FibonacciSeriesRecursion()
	case 44:
		q44CountVowelsConsonants()
	case 45:
		q45CountEvenOdd()
	case 46:
		q46PrimeCheckV2()
	case 47:
		q47CountDigits()
	case 48:
		q48SumArrayElements()
	case 49:
		q49LowercaseToUppercase()
	case 50:
		q50MaxMinArray()
	default:
		fmt.Println("Invalid choice. Please select 1-50.")
	}
}
