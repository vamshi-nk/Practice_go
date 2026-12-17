package main

import "fmt"

// a simple example

// interface , just the contract
type Animal interface {
	makesound() string
}

// empty struct
type Dog struct{}

// method , calling makesound function and return's string
func (d Dog) makesound() string {
	return "Woof"
}

// another empty string
type Cat struct{}

// method
func (c Cat) makesound() string {
	return "Meow"
}

// This function accepts ANY Animal
func speak(a Animal) {
	fmt.Println(a.makesound())
}
