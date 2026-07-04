package main

import "fmt"

func vals() (int , int)  {
	return 3 ,7
}

func multiVal () {
	a , b := vals()
    fmt.Println(a)
    fmt.Println(b)

    // 'blank identifier' "_"
    _,c := vals()
    fmt.Println(c)
}