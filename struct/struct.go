package main

import (
	"fmt"
)

// A struct is a container that groups related pieces of data together under one name
type vertex struct {
	i, j int
}

// Another example
type student struct {
	Name  string
	Age   int
	Class string
}

// Struct embedding allows you to include one struct inside another struct without explicitly declaring a field name.
type cs_class struct {
	student // receving student struct
	Section string
	Roll_no int
}

func main() {
	// always use 2nd method unless struct is very small

	// method 1 : positional (order matters)
	v1 := vertex{1, 2}

	// method 2 : named fields (safe,clear)
	// always use this method
	v2 := vertex{i: 3, j: 4}

	// method 3 : zero value - feilds get default zero value
	var v3 vertex

	fmt.Println(v1, v2, v3) // output : {1 2} {3 4} {0 0}

	// accessing feilds with a (.)dot
	fmt.Println(v1.i) // 1
	fmt.Println(v2.j) // 4

	// modify feilds
	v3.i = 10
	v3.j = 20
	fmt.Println(v3) // {10 20}

	// another example

	s := student{
		Name:  "Vamshi",
		Age:   22,
		Class: "cs",
	}
	fmt.Println(s.Name)

	// %+v is a handy format verb that prints field names along with values — super useful when debugging.
	fmt.Printf("%+v\n", s)

	// struct embedding example
	c := cs_class{
		student: student{
			Name:  "Vamshi",
			Age:   22,
			Class: "Computer Science",
		},
		Section: "A",
		Roll_no: 21,
	}
	// Access embedd struct fields directly
	fmt.Println("Name :", c.Name)
	fmt.Println("Age :", c.Age)
	fmt.Println("Class :", c.Class)

	//Access fields of cs_class
	fmt.Println("Section:", c.Section)
	fmt.Println("Roll Number:", c.Roll_no)

	// Access the embedded struct itself
	fmt.Printf("\nFull details: %+v\n", c)
}

/*

output :

{Name:Vamshi Age:22 Class:cs}
Name : Vamshi
Age : 22
Class : Computer Science
Section: A
Roll Number: 21

Full details: {student:{Name:Vamshi Age:22 Class:Computer Science} Section:A Roll_no:21}

*/
