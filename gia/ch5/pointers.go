package main

import "fmt"

// pass variable by reference, instead of by value
func main() {
	x := 5
	increment(&x)  // pass memory address of x
	fmt.Println(x) // prints 6
}

func increment(x *int) { // accepts pointer
	*x++ // dereference pointer to really increment x (not a copy)
}
