package main

import (
	"fmt"
	"maps"
)

func main() {
	m := make(map[string]int)

	m["k1"] = 7
	m["k2"] = 13

	fmt.Println("map: ", m)

	v1 := m["k1"]
	fmt.Println("v1: ", v1)

	v3 := m["k3"]
	fmt.Println("v3: ", v3)

	fmt.Println("len: ", len(m))

	//  builtin delete removes key/value pairs from a map.
	delete(m, "k2")

	// to remove all key-value pairs use 'clear'
	clear(m)

	fmt.Println("map: ", m)

	// when you access a key that doesn't exist, Go returns the zero value of the map's value type
	// so you cannot tell that value not exists because value can be zero
	// in short when we look up a key in a map it returns value as well as its presence in boolean type

	value, present := m["k2"]
	fmt.Println("value:", value, "prs:", present)

	// you can declare and initialize map at a time
	n := map[string]int{
		"foo": 1,
		"bar": 2,
	}

	fmt.Println("map" , n)

	n2 := map[string]int{
		"foo":1,
		"bar" : 2,
	}

	if maps.Equal(n,n2){
		fmt.Println("n==n2")
	}

}
