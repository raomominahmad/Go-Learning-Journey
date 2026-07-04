package main

import "fmt"

// retutn type anonymous func() of type int
func intSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}

}

// closure is a function that retain the value of changing variable inside it instead of destroying it after completion
func closureRunner() {
	nextInt := intSeq()

	fmt.Println(nextInt())
	fmt.Println(nextInt())
	fmt.Println(nextInt())

	newInts := intSeq()
	fmt.Println(newInts())
}
