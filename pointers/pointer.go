package main

import (
	"fmt"
)

//  pointers in functions
func changeAge(age *int) {
	*age = 25
}

// pointer in structs
type Student struct {
	name string
	age  int
}

// pointer in method, creating method for strudent
// s student is reciever, s is reciever variable , display is method name
func (s *Student) updateAge() {
	s.age = 25
	fmt.Println("Name : ", s.name)
	fmt.Println("Age : ", s.age)
}

func updateStudent(s *Student) {
	s.age = 25
}

func main() {
	//basics
	i, j := 20, 40

	p := &i         // p is pointing the value of i , uses & for this
	fmt.Println(*p) // read i value  through pointer, uses *
	*p = 25         // set new i value through the pointer
	fmt.Println(i)  // new i value

	ptr := &j
	fmt.Println(ptr)  // prints the adress of value
	fmt.Println(*ptr) // prints the value
	*ptr = *ptr / 10  // dividison of j using pointer
	fmt.Println(j)    // new j value

	// function example
	age := 22
	changeAge(&age)
	fmt.Println(age)

	// struct example
	student := Student{
		name: "Vamshi",
		age:  22,
	}
	fmt.Println(student)
	updateStudent(&student)
	fmt.Println(student)

	// method example

	student_2 := Student{
		name: "Krishna",
		age:  21,
	}
	student_2.updateAge()
}
