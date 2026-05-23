package main

import (
	"fmt"
	"sync"
)

func main(){
	fmt.Println("Hello, World!")
	myCh := make(chan int,5)
	wg := &sync.WaitGroup{}
	wg.Add(2)
	go func(ch chan<- int, wg *sync.WaitGroup){
		val , isOpen := <-myCh
		fmt.Println(val, isOpen)
		//fmt.Println(<-myCh)
		wg.Done()
	}(myCh, wg)

	go func(ch <-chan int, wg *sync.WaitGroup){
		myCh <- 42
		// myCh <- 43
		close(myCh)
		wg.Done()
	}(myCh, wg)
	wg.Wait()

}