package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("===== File Handling in Go =====")

	content := "Hello, I am learning Go!"

	// ===== CREATING / WRITING A FILE =====
	// os.Create() - creates a new file (or truncates if exists)
	// Returns: file handle, error
	file, err := os.Create("./test.txt")

	// ===== ERROR HANDLING =====
	// panic() - stops program immediately with error message
	// Use for unrecoverable errors
	if err != nil {
		panic(err)
	}

	// ===== DEFER CLOSE =====
	// Always close files! defer ensures it happens
	defer file.Close()

	// ===== WRITING TO FILE =====
	// io.WriteString() - writes string to file
	// Returns: number of bytes written, error
	length, err := io.WriteString(file, content)
	if err != nil {
		panic(err)
	}
	fmt.Println("Bytes written:", length)

	// ===== READING FILE =====
	readFile("./test.txt")
}

func readFile(filename string) {
	fmt.Println("\n--- Reading File ---")

	// ===== READING ENTIRE FILE =====
	// os.ReadFile() - reads entire file into memory
	// Returns: []byte (byte slice), error
	// Note: ioutil.ReadFile is deprecated, use os.ReadFile
	databytes, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	// ===== CONVERT BYTES TO STRING =====
	// string(databytes) - converts []byte to string
	fmt.Println("File content:", string(databytes))

	// ===== CHECK FILE INFO =====
	fileInfo, _ := os.Stat(filename)
	fmt.Println("File name:", fileInfo.Name())
	fmt.Println("File size:", fileInfo.Size(), "bytes")
}

// ===== OTHER USEFUL FILE OPERATIONS =====
//
// os.Open(name)       - open file for READING only
// os.Create(name)     - create file for WRITING
// os.Remove(name)     - delete a file
// os.Rename(old,new)  - rename/move a file
// os.Mkdir(name,perm) - create directory
// os.ReadFile(name)   - read entire file (Go 1.16+)
// os.WriteFile(name, data, perm) - write entire file
