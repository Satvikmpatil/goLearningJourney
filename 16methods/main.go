package main

import "fmt"

// ===== STRUCT DEFINITION =====
type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

// ===== WHAT IS A METHOD? =====
// A function attached to a type (struct)
// Syntax: func (receiver Type) MethodName() { }
// The receiver (u User) is like "this" or "self" in other languages

// ===== METHOD WITH VALUE RECEIVER =====
// (u User) - gets a COPY of the struct
// Changes inside won't affect original
func (u User) GetStatus() {
	fmt.Printf("Status: %v\n", u.Status)
}

// ===== PROBLEM: Value receiver makes a copy =====
// This method changes the COPY, not the original!
func (u User) NewMailWrong(newEmail string) {
	u.Email = newEmail          // changes copy only
	fmt.Println("Inside method:", u.Email) // shows new email
}

// ===== SOLUTION: Pointer receiver =====
// (u *User) - gets the ACTUAL struct (pointer)
// Changes inside WILL affect original
func (u *User) NewMail(newEmail string) {
	u.Email = newEmail // changes the original!
}

func main() {
	fmt.Println("===== Methods in Go =====")

	Satvik := User{"Satvik Patil", "satvik@google.com", true, 28}
	fmt.Printf("%+v\n", Satvik)

	// ===== CALLING METHODS =====
	// Use dot notation: instance.Method()
	Satvik.GetStatus()

	// ===== VALUE vs POINTER RECEIVER =====
	fmt.Println("\nOriginal Email:", Satvik.Email)

	Satvik.NewMailWrong("wrong@test.com")
	fmt.Println("After NewMailWrong:", Satvik.Email) // Still old email!

	Satvik.NewMail("satvik@newemail.com")
	fmt.Println("After NewMail:", Satvik.Email) // Changed!
}
