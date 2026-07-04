package main

import "fmt"

func fact(n int) int {

	if n == 0 {
		return 1
	}

	return n * fact(n-1)
}

func main() {
	fmt.Println(fact(9))

	// fib points to this anonymous function.
	var fib func(n int) int

	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-2) + fib(n-1)
	}

	fmt.Println(fib(7))
}
