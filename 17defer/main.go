package main

import "fmt"

func main() {
	fmt.Println("===== Defer in Go =====")

	// ===== WHAT IS DEFER? =====
	// "defer" schedules a function to run AFTER the surrounding function returns
	// Think of it as: "do this later, just before I exit"

	// ===== BASIC DEFER =====
	defer fmt.Println("one")   // runs 3rd (last deferred)
	defer fmt.Println("two")   // runs 2nd
	defer fmt.Println("three") // runs 1st (most recent defer)

	fmt.Println("zero") // runs immediately

	// ===== LIFO ORDER (Stack) =====
	// Deferred calls run in LIFO order
	// LIFO = Last In, First Out (like a stack of plates)
	//
	// Output will be:
	// zero    ← runs immediately
	// three   ← last defer runs first
	// two
	// one     ← first defer runs last

	mydif()
}

func mydif() {
	fmt.Println("\n--- Defer in loop ---")

	// ===== DEFER IN LOOP =====
	// Each iteration adds a defer to the stack
	for i := 0; i < 5; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("Loop finished")

	// Output:
	// Loop finished
	// 4  ← last deferred
	// 3
	// 2
	// 1
	// 0  ← first deferred
}

// ===== COMMON USE CASES =====
//
// 1. Closing files:
//    file, _ := os.Open("test.txt")
//    defer file.Close()  // ensures file is closed when function exits
//
// 2. Closing database connections:
//    db, _ := sql.Open(...)
//    defer db.Close()
//
// 3. Unlocking mutex:
//    mutex.Lock()
//    defer mutex.Unlock()
