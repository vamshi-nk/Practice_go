package main

import (
	"fmt"
)

// generics solves the ,
// writing code that works with multiple data types without duplicating the implementation.

/* example

func printInt(value int){
	fmt.Println(value)
}

func printString(value string){
	fmt.Println(value)
}

to solve this repeation of code , we're going to use Generics
*/

// generic function to accept differernt types

// T is Type parameter
// any	Any type is allowed
// value T	Parameter has type T
// [T any]	Generic type parameter declaration this is the most important
// this tells Don't decide the type of this function yet. Let the caller provide a type.

func printValue[T any](value T) {
	fmt.Println(value)
}

// we only want to use pass int and float types, we use interface in palce of any
// we can use letter ,generally dev uses  T
// we can also directly implement without interface like [V int | float]

// this know as type constraints
func printIntFloat[V interface {
	int16 | int32 | float32 | float64
}](value V) {
	fmt.Println(value)
}

// clean way of type constrain
type stringbool interface {
	string | bool
}

func printStringBool[S stringbool](value S) {
	fmt.Println(value)
}
func main() {
	printValue[int](100)
	printValue[string]("Hello World")
	// we can remove type arguments here, go can automatically does it

	printValue(45.232)
	printValue(false)

	//printIntFLoat func
	// this will be compiler error go default for inter is int
	// we only used int 32 and 64, we add int it will accept
	//printIntFloat(523)

	printIntFloat(int32(342))
	printIntFloat(23.322)

	// non int or float
	//error string does not satisfy interface{int16 | int32 | float32 | float64} (string missing in int16 | int32 | float32 | float64)
	//printIntFloat("Hello ")

	// stringbool
	printStringBool("Hello")
	printStringBool(true)

}
