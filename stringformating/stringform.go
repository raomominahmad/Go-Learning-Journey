package main

import (
	"fmt"
	"os"
)

// fmt.Printf() Prints a formatted string to standard out
// fmt.Sprint() Returns the formatted string

type point struct {
	x , y int
}

func main()  {

 p:= point {1,2}

//  %v defualt formatter

 fmt.Printf("struct1: %v\n" , p)
  
 fmt.Printf("struct2: %+v\n" , p)
 
 fmt.Printf("struct3: %#v\n" , p)

// %T print the type of value

fmt.Printf("type:  %T\n" , p)

// %t formatting boolean
fmt.Printf("bool: %t\n" , true)

// %d for standard base-10 formatting
fmt.Printf("int: %d\n" , 123)

// %b for binary representation
fmt.Printf("binary: %b\n" , 14)

// %c prints charachter corresponding to given integer
fmt.Printf("char: %c\n",33)

// %x provides hex encoding
fmt.Printf("hex: %x\n" , 456)

// %f , %e and %E for float

fmt.Printf("float1: %f\n" , 78.9)
fmt.Printf("float2: %e\n" , 1234000000.0)
fmt.Printf("float3: %E\n" , 1234000000.0)

// %s for basic string , %q for double quotes and it prints Go escaped output ( prints as it is written )
// %x prints string in hex on basis of ASCII value

fmt.Printf("str1: %s\n" , "\"string\"")
fmt.Printf("str2: %q\n" , "\"string\"")
fmt.Printf("str3: %x\n", "hex this")


// %p for pointer

fmt.Printf("pointer: %p\n" , &p)



// os.Stdout.Sprintf formats and returns the formatted string without printing
s := fmt.Sprintf("sprintf:  a %s " , "string")
fmt.Println(s)

fmt.Fprintf(os.Stdout, "io: an %s\n" , "error")


}

