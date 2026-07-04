// A variadic function is a function that can accept zero or more arguments of the same type.
package main

import "fmt"

// this function will take an arbitrary number of ints as arguments.

// ... tells Go to collect all the passed arguments into a slice.
func sum(nums ...int) {
	fmt.Println(nums, "")
	total := 0

	// For a slice or array, range returns two values on each iteration
	// index, value := -range nums
	for _, num := range nums {
		total += num
	}

	fmt.Println(total)

}

func varDiac() {
	sum(1, 2)
	sum(1, 2, 3)

	nums := []int{1, 2, 3, 4}
	sum(nums...)
}
