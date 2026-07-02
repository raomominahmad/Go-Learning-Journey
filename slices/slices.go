package main

import (
	"fmt"
	"slices"
)

func main() {
	var s []string
	fmt.Println("unint:", s, s == nil)

	s = make([]string, 3)
	//  By default a new slice’s capacity is equal to its length;
	fmt.Println("emp: ", s, "len: ", len(s), "cap:", cap(s))

	s[0] = "a"
	s[1] = "b"
	s[2] = "c"

	fmt.Println("set:", s)
	fmt.Println("get:", s[2])
	// length
	fmt.Println("len: ", len(s))

	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("append:", s)

	// copy one slice to other
	c := make([]string, len(s))

	copy(c, s)

	fmt.Println("copy: ", c)

	// [start:end] start to end-1
	l := s[2:5]

	fmt.Println("slice: ", l)

	// This slices up to (but excluding) s[5].
	l = s[:5]
	fmt.Println("slice: ", l)

	l = s[2:]
	fmt.Println("slice: ", l)

	// We can declare and initialize a variable for slice in a single line as well.

	t:= [] string{"g","h","i"}
	fmt.Println("dcl:" , t)

	t2 := [] string{"g","h","i"}
	if slices.Equal(t,t2){
		fmt.Println("t == t2" )
	}

	// Slices can be composed into multi-dimensional data structures.
	twoD := make([][]int,3)
	for i:= range 3 {
		innerLen := i + 1
		twoD[i] = make([]int , innerLen)
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}

	fmt.Println("2d: ",twoD)
}
