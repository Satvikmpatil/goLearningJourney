package main

import "fmt"

// ===== WHAT IS A STRUCT? =====
// A collection of fields (variables) grouped together
// Like a blueprint for creating objects
// Similar to "class" in other languages (but no inheritance)

// ===== DEFINING A STRUCT =====
// type StructName struct { fields }
type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

func main() {
	fmt.Println("===== Structs in Go =====")

	// ===== CREATING A STRUCT INSTANCE =====
	// Way 1: Values in order (must match field order)
	Satvik := User{"Satvik Patil", "satvik@google.com", true, 28}

	// Way 2: Named fields (order doesn't matter, recommended)
	// Rohit := User{
	//     Name:   "Rohit",
	//     Email:  "rohit@test.com",
	//     Status: true,
	//     Age:    25,
	// }

	// ===== PRINTING STRUCTS =====
	fmt.Println(Satvik)          // {Satvik Patil satvik@google.com true 28}
	fmt.Printf("%+v\n", Satvik)  // {Name:Satvik Patil Email:satvik@google.com Status:true Age:28}
	//          ↑ %+v shows field names too!

	// ===== ACCESSING FIELDS =====
	// Use dot notation: structInstance.FieldName
	fmt.Println("Name:", Satvik.Name)
	fmt.Println("Email:", Satvik.Email)
	fmt.Println("Age:", Satvik.Age)

	// ===== MODIFYING FIELDS =====
	Satvik.Age = 29
	fmt.Println("Updated Age:", Satvik.Age)
}
