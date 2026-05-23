package main

import (
	"encoding/json" // encoding/json - for JSON encoding/decoding
	"fmt"
)

// ===== STRUCT WITH JSON TAGS =====
// Tags tell Go how to map struct fields to JSON keys
//
// `json:"name"`     - use "name" as JSON key (instead of field name)
// `json:"-"`        - SKIP this field (won't appear in JSON)
// `json:",omitempty"` - skip if value is empty/zero

type Course struct {
	Name     string   `json:"coursename"`      // JSON key: "coursename"
	Price    int      // No tag = uses field name "Price"
	Platform string   `json:"website"`         // JSON key: "website"
	Password string   `json:"-"`               // HIDDEN - never in JSON!
	Tags     []string `json:"tags,omitempty"`  // Skip if nil/empty
}

func main() {
	fmt.Println("===== JSON in Go =====")

	fmt.Println("\n--- Encoding (Struct → JSON) ---")
	EncodeJson()

	fmt.Println("\n--- Decoding (JSON → Struct) ---")
	DecodeJson()
}

// ===== ENCODING: Go Struct → JSON String =====
func EncodeJson() {
	localcourses := []Course{
		{"ReactJs", 299, "Udemy", "abc123", []string{"web-dev", "frontend"}},
		{"MERN", 199, "Udemy", "def456", []string{"fullstack", "web-dev"}},
		{"Angular", 299, "Udemy", "ghi789", nil}, // nil tags = omitted
	}

	// json.Marshal()       - compact JSON
	// json.MarshalIndent() - pretty JSON with indentation
	// Parameters: (data, prefix, indent)
	finalJson, err := json.MarshalIndent(localcourses, "", "  ")
	CheckErr(err)
	fmt.Printf("%s\n", finalJson)
	// Notice: Password is NOT in output (json:"-")
	// Notice: Angular has no tags (omitempty)
}

// ===== DECODING: JSON String → Go Struct =====
func DecodeJson() {
	// JSON data (usually from API/file)
	jsonDataFromWeb := []byte(`
	{
		"coursename": "ReactJs",
		"Price": 299,
		"website": "Udemy",
		"tags": ["web-dev", "frontend"]
	}
	`)

	// ===== METHOD 1: Decode into Struct =====
	// When you know the structure
	var localCourse Course

	// json.Valid() - check if JSON is valid
	if json.Valid(jsonDataFromWeb) {
		// json.Unmarshal() - decode JSON into struct
		// Pass pointer (&) so it can modify the variable
		json.Unmarshal(jsonDataFromWeb, &localCourse)
		fmt.Printf("Struct: %+v\n", localCourse)
	} else {
		fmt.Println("Invalid JSON!")
	}

	// ===== METHOD 2: Decode into Map =====
	// When you DON'T know the structure
	// interface{} = any type (like "any" in TypeScript)
	var myCourses map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myCourses)

	fmt.Println("\nMap:", myCourses)

	// Loop through map
	for key, val := range myCourses {
		fmt.Printf("Key: %v, Value: %v, Type: %T\n", key, val, val)
	}
}

func CheckErr(err error) {
	if err != nil {
		panic(err)
	}
}
