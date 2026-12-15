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

// normal method
// e Employee is variable and e is reciever variable
// display is the method name we can give any name
func (e Employee) display() {
	fmt.Println("Name : ", e.name)
	fmt.Println("Age : ", e.age)
	fmt.Println("Salary : ", e.salary)
}

// method with pointer , for salary increment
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

	employee_2 := Employee{
		name:   "Krishna",
		age:    25,
		salary: 70000,
	}
	employee_2.salaryIncrement(5000)
}
