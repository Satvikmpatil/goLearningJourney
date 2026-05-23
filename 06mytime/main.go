package main

import (
	"fmt"
	"runtime" // runtime - info about Go runtime (CPUs, memory, etc.)
	"time"    // time - working with dates and time
)

func main() {
	// ===== GET CURRENT TIME =====
	// time.Now() - returns current date and time
	presentTime := time.Now()
	fmt.Println("Present Time Is:", presentTime)

	// ===== FORMAT TIME =====
	// Format() - converts time to a readable string
	//
	// IMPORTANT: Go uses a REFERENCE DATE for formatting:
	// Mon Jan 2 15:04:05 MST 2006
	// (January 2nd, 2006 at 3:04:05 PM)
	//
	// 01 = Month    |  02 = Day      |  2006 = Year
	// 15 = Hour(24) |  04 = Minutes  |  05 = Seconds
	// Monday = Weekday name
	fmt.Println("Formatted:", presentTime.Format("01-02-2006 15:04:05 Monday"))

	// ===== CREATE CUSTOM DATE =====
	// time.Date(year, month, day, hour, min, sec, nanosec, timezone)
	// time.UTC = Universal Time Coordinated (standard timezone)
	createTime := time.Date(2020, time.March, 14, 10, 30, 0, 0, time.UTC)
	fmt.Println("Custom Date:", createTime.String())

	// ===== BONUS: RUNTIME INFO =====
	// runtime.NumCPU() - shows how many CPU cores your computer has
	fmt.Println("Number of CPUs:", runtime.NumCPU())
}
