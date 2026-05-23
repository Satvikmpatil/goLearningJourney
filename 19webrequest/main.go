package main

import (
	"fmt"
	"io"
	"net/http" // net/http - package for HTTP client & server
)

const url = "https://www.google.com/"

func main() {
	fmt.Println("===== HTTP Web Requests =====")

	// ===== MAKING A GET REQUEST =====
	// http.Get(url) - sends a GET request to the URL
	// Returns: response object, error
	resp, err := http.Get(url)
	checkNil(err)

	// ===== RESPONSE OBJECT =====
	// resp.Status      - "200 OK"
	// resp.StatusCode  - 200
	// resp.Body        - the actual content (needs to be read)
	// resp.Header      - response headers
	fmt.Println("Status:", resp.Status)
	fmt.Println("Status Code:", resp.StatusCode)
	fmt.Printf("Response Type: %T\n", resp)

	// ===== IMPORTANT: Close the Body =====
	// Response body must be closed to free resources
	// Use defer to ensure it happens
	defer resp.Body.Close()

	// ===== READING RESPONSE BODY =====
	// io.ReadAll() reads all data from response body
	// Returns: []byte, error
	// Note: ioutil.ReadAll is deprecated, use io.ReadAll
	data, err := io.ReadAll(resp.Body)
	checkNil(err)

	// ===== CONVERT TO STRING =====
	content := string(data)
	fmt.Println("\n--- Response Body (first 500 chars) ---")
	if len(content) > 500 {
		fmt.Println(content[:500] + "...")
	} else {
		fmt.Println(content)
	}

	// ===== CONTENT LENGTH =====
	fmt.Println("\nTotal bytes received:", len(data))
}

// ===== HELPER: Error Checker =====
func checkNil(err error) {
	if err != nil {
		panic(err)
	}
}

// ===== OTHER HTTP METHODS =====
//
// http.Get(url)           - GET request
// http.Post(url, type, body) - POST request
// http.PostForm(url, data)   - POST form data
//
// For more control, use http.Client:
// client := &http.Client{}
// req, _ := http.NewRequest("PUT", url, body)
// resp, _ := client.Do(req)
