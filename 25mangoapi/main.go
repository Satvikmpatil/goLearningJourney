package main

import (
	"fmt"
	"log"
	"mangoapi/router"
	"net/http"
)

func main() {
	fmt.Println("Hello, World!")
	r := router.Router()
	fmt.Println("Starting server at port 4000")
	log.Fatal(http.ListenAndServe(":4000", r))
}
