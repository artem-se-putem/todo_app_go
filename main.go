package main

import "fmt"

func main() {
	var counter int32
	atomicIncrementIfEven(&counter)
	fmt.Println(counter)
}

func atomicIncrementIfEven(counter *int32) int32{
	return *counter
}