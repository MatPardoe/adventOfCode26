package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Hello, World!")
	start := time.Now()
	// in preperation for when I try and brute foce somthing for a little to long
	elapsed := time.Since(start)
	fmt.Println(elapsed.Seconds())
}
