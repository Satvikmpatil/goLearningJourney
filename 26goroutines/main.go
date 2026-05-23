package main

import (
	"fmt"
	// "time"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var wg sync.WaitGroup
var mut sync.Mutex

func main() {
	// fmt.Println("Goroutines in Golang")
	// go greeter("Hello")
	// greeter("world")
	websites := []string{
		"https://www.google.com",
		"https://www.facebook.com",
	}
	for _, web := range websites {
		go getStatusCode(web)
		wg.Add(1)
	}
	wg.Wait()
	fmt.Println("Signals:", signals)
}

// func greeter(s string){
// 	for i :=0; i<5; i++{
// 		time.Sleep(100 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }

func getStatusCode(endpoint string) {
	defer wg.Done()
	res, err := http.Get(endpoint)
	if err != nil {
		panic(err)
	}else{
		mut.Lock()
		signals = append(signals, endpoint)
		mut.Unlock()
		fmt.Printf("Status code for %s : %d\n", endpoint, res.StatusCode)
	}
}