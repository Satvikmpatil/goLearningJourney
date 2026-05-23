package main

import (
	"fmt"
	"net/url" // net/url - package for parsing and building URLs
)

const urlStr = "https://lco.dev:8080/learn?coursename=golang&paymentid=1234"

func main() {
	fmt.Println("===== URL Parsing in Go =====")
	fmt.Println("URL:", urlStr)

	// ===== PARSING A URL =====
	// url.Parse() - breaks URL into parts
	// Returns: *url.URL struct, error
	result, _ := url.Parse(urlStr)

	// ===== URL PARTS =====
	// https://lco.dev:8080/learn?coursename=golang&paymentid=1234
	// └─┬─┘  └──┬──┘└─┬─┘└─┬──┘└────────────┬────────────────┘
	// Scheme  Host  Port  Path           RawQuery

	fmt.Println("\n--- URL Components ---")
	fmt.Println("Scheme:", result.Scheme)     // https
	fmt.Println("Host:", result.Host)         // lco.dev:8080
	fmt.Println("Hostname:", result.Hostname()) // lco.dev (without port)
	fmt.Println("Port:", result.Port())       // 8080
	fmt.Println("Path:", result.Path)         // /learn
	fmt.Println("RawQuery:", result.RawQuery) // coursename=golang&paymentid=1234

	// ===== PARSING QUERY PARAMETERS =====
	// Query() - parses query string into map
	// Returns: url.Values (map[string][]string)
	qparams := result.Query()
	fmt.Printf("\nQuery Type: %T\n", qparams)

	fmt.Println("\n--- Query Parameters ---")
	fmt.Println("coursename:", qparams["coursename"]) // [golang]
	fmt.Println("paymentid:", qparams["paymentid"])   // [1234]

	// Get single value (not slice)
	fmt.Println("coursename (Get):", qparams.Get("coursename")) // golang

	// Loop through all query params
	fmt.Println("\n--- All Query Params ---")
	for key, val := range qparams {
		fmt.Printf("%s = %s\n", key, val)
	}

	// ===== BUILDING A URL =====
	// Create URL struct and convert to string
	partUrl := &url.URL{
		Scheme:   "https",
		Host:     "lco.dev:8080",
		Path:     "/css",
		RawQuery: "user=satvik",
	}
	anotherUrl := partUrl.String()
	fmt.Println("\n--- Built URL ---")
	fmt.Println("New URL:", anotherUrl)
}
