package main

import (
	"fmt"
)

//

// struct
type Employee struct {
	name   string
	age    int
	salary int
}

// value reciever method
// e Employee is variable and e is reciever variable
// display is the method name we can give any name
func (e Employee) display() {
	fmt.Println("Name : ", e.name)
	fmt.Println("Age : ", e.age)
	fmt.Println("Salary : ", e.salary)
}

// pointer reciever method
// without pointer only copy of salary value changes
// amount is beign used so we can change in main func
func (e *Employee) salaryIncrement(amount int) {
	e.salary += amount
	e.display() // we can use another method in this method
}

func main() {
	employee_1 := Employee{
		name:   "Vamshi",
		age:    22,
		salary: 50000,
	}
	employee_1.display()

	// pointer reciever method example

	employee_2 := Employee{
		name:   "Krishna",
		age:    25,
		salary: 70000,
	}
	// Pointer receiver method
	// Normally, when passing a struct to a function that expects *Employee,
	// we explicitly use &employee_2 to pass its memory address.
	(&employee_2).salaryIncrement(5000)

	// However, when calling a pointer receiver method on an addressable variable,
	// Go automatically takes its address.
	//
	// Both calls are equivalent:
	//
	// (&employee_2).salaryIncrement(5000)
	// employee_2.salaryIncrement(5000)
	//
	// Go automatically takes the address
	employee_2.salaryIncrement(5000)
}
