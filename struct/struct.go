package main

import (
	"fmt"
	
)
// A struct is just a container that groups related pieces of data together under one name 
type vertex struct{
	i,j int

}

// Another example
type studen struct{
	Name string
	Age int
	Class string
	
}

func main(){
	// always use 2nd method unless struct is very small 

	// method 1 : positional (order matters)
	v1 := vertex{1,2}

	// method 2 : named fields (safe,clear)
	v2 := vertex{i:3, j:4}

	// method 3 : zero value - feilds get default zero value 
	var v3 vertex

	fmt.Println(v1,v2,v3) // output : {1 2} {3 4} {0 0}

	// accessing feilds with a (.)dot
	fmt.Println(v1.i)	// 1
	fmt.Println(v2.j)	// 4

	// modify feilds
	v3.i = 10
	v3.j = 20
	fmt.Println(v3)		// {10 20}

	// another example

	s := studen{Name : "Vamshi", Age : 22, Class: "cs"}
	fmt.Println(s.Name)

	// %+v is a handy format verb that prints field names along with values — super useful when debugging.
	fmt.Printf("%+v\n",s)	
}
