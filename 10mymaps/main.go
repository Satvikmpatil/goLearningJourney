package main

import "fmt"

func main() {
	// ===== WHAT IS A MAP? =====
	// A collection of key-value pairs (like a dictionary)
	// Keys are unique, values can repeat
	// Syntax: map[keyType]valueType

	// ===== CREATING A MAP =====
	// make(map[keyType]valueType)
	mymap := make(map[string]string)

	// ===== ADDING KEY-VALUE PAIRS =====
	// map[key] = value
	mymap["st"] = "cr7"  // key: "st", value: "cr7"
	mymap["cm"] = "m10"  // key: "cm", value: "m10"

	fmt.Println("My map:", mymap)

	// ===== LENGTH =====
	// len(map) - returns number of key-value pairs
	fmt.Println("Length of my map:", len(mymap))

	// ===== DELETE =====
	// delete(map, key) - removes a key-value pair
	delete(mymap, "st")
	fmt.Println("After deletion:", mymap)

	// ===== ACCESSING VALUES =====
	fmt.Println("Value of cm:", mymap["cm"])

	// ===== CHECK IF KEY EXISTS =====
	// Returns (value, exists)
	// exists is true if key found, false otherwise
	value, exists := mymap["cm"]
	if exists {
		fmt.Println("Key 'cm' exists with value:", value)
	}

	// ===== ANOTHER WAY TO CREATE MAP =====
	// Direct initialization
	players := map[string]int{
		"Ronaldo": 7,
		"Messi":   10,
		"Neymar":  11,
	}
	fmt.Println("Players:", players)

	// ===== LOOP THROUGH MAP =====
	for key, value := range players {
		fmt.Printf("%s wears number %d\n", key, value)
	}
}
