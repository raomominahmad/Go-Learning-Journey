package main

import "fmt"

func zeroVal(iVal int) {
	iVal = 0
}

func zeroptr(iptr *int) {
	// Dereferencing the pointer and assigning the value
	*iptr = 0
}

func main() {
	i := 1
	fmt.Println("initial:", i)

	zeroVal(i)
	fmt.Println("zeroVal:", i)

	zeroptr(&i)
	fmt.Println("zeroPtr:", i)

	fmt.Println("pointer:", &i)

// A new pointer to a value can be created with the builtin function new
	p := new(42) 

	fmt.Println("Value at *p:", *p)
	zeroptr(p)
	fmt.Println("Address of p:", p)

	
	
}