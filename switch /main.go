package main

import (
	"fmt"
	"time"
)

func main(){
	// simple switch 
	i:=5

	switch i {
	case 1:
		fmt.Println("One")
	case 2:
		fmt.Println("Two")
	case 3:
		fmt.Println("Three")
	case 4:
		fmt.Println("Four")
	default:
		fmt.Println("Other")
	}

	// switch case with multiple conditions

	switch time.Now().Weekday(){
	case time.Saturday, time.Sunday :
		fmt.Println("It's a weekend buddy.")
	default:
		fmt.Println("It's a weekday bro")
	}

	// type switch

	whoAmI := func (i interface{})  {
		switch i.(type){
		case int :
			fmt.Println("It's an interger")
		case string :
			fmt.Println("It's a string")
		case bool :
			fmt.Println("It's a boolean")
		default:
			fmt.Println("Other")
		}

		
	}

	whoAmI(55)

}
