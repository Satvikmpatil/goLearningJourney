package main

import "fmt"

func main() {
	fmt.Println("===== Loops in Go =====")

	// ===== IMPORTANT: Go has ONLY "for" loop =====
	// No while, no do-while - "for" does everything!

	days := []string{"Sun", "Mon", "Tue", "Wed"}

	// ===== TYPE 1: Classic for loop =====
	// for initialization; condition; increment { }
	fmt.Println("--- Classic for loop ---")
	for d := 0; d < len(days); d++ {
		fmt.Println(days[d])
	}

	// ===== TYPE 2: Range loop (index only) =====
	// for index := range collection { }
	fmt.Println("--- Range (index only) ---")
	for i := range days {
		fmt.Println(days[i])
	}

	// ===== TYPE 3: Range loop (index + value) =====
	// for index, value := range collection { }
	fmt.Println("--- Range (index + value) ---")
	for ind, day := range days {
		fmt.Printf("Index: %v, Day: %v\n", ind, day)
	}

	// ===== TYPE 4: While-style loop =====
	// for condition { } (no init, no increment)
	fmt.Println("--- While-style loop ---")
	val := 1
	for val <= 3 {
		fmt.Println(val)
		val++
	}

	// ===== TYPE 5: Infinite loop =====
	// for { } - runs forever (use break to exit)
	// count := 0
	// for {
	//     if count >= 3 { break }
	//     count++
	// }

	// ===== BREAK & CONTINUE =====
	fmt.Println("--- Break & Continue ---")
	for i := 1; i <= 5; i++ {
		if i == 3 {
			continue // skip this iteration, go to next
		}
		if i == 5 {
			break // exit the loop completely
		}
		fmt.Println(i)
	}
	// Output: 1, 2, 4 (skips 3, stops at 5)

	// ===== GOTO (avoid using - bad practice) =====
	// Jumps to a labeled statement
	// goto labelName
	// labelName:
	//     code here
}
