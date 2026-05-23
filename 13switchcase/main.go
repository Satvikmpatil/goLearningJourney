package main

import (
	"fmt"
	"math/rand" // math/rand - for generating random numbers
	"time"
)

func main() {
	fmt.Println("===== Switch Case =====")

	// ===== RANDOM NUMBER GENERATION =====
	// rand.Seed() - initializes random with current time (for true randomness)
	// rand.Intn(6) - gives 0 to 5, so +1 makes it 1 to 6 (like a dice)
	rand.Seed(time.Now().UnixNano())
	diceNum := rand.Intn(6) + 1
	fmt.Println("Dice rolled:", diceNum)

	// ===== SWITCH STATEMENT =====
	// Cleaner alternative to multiple if-else
	// NO "break" needed - Go stops automatically after a match
	// "default" runs if no case matches

	switch diceNum {
	case 1:
		fmt.Println("You got ONE")
	case 2:
		fmt.Println("You got TWO")
	case 3:
		fmt.Println("You got THREE")
		fallthrough // continues to next case (rare, use carefully)
	case 4:
		fmt.Println("You got FOUR")
	case 5:
		fmt.Println("You got FIVE")
	case 6:
		fmt.Println("You got SIX")
	default:
		fmt.Println("Invalid number")
	}

	// ===== MULTIPLE VALUES IN ONE CASE =====
	switch diceNum {
	case 1, 2, 3:
		fmt.Println("Low roll (1-3)")
	case 4, 5, 6:
		fmt.Println("High roll (4-6)")
	}

	// ===== SWITCH WITHOUT EXPRESSION =====
	// Acts like if-else chain
	switch {
	case diceNum < 3:
		fmt.Println("Very low")
	case diceNum >= 3 && diceNum <= 4:
		fmt.Println("Medium")
	case diceNum > 4:
		fmt.Println("High")
	}
}
