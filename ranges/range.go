package main

import (
	"fmt"

)

// range used for  iteration over data structures
var pow = []int{1,2,4,8,16,32,64}

func main(){
	// i index , v value 
	
	for i, v := range pow {
		fmt.Printf("2 * %d = %d\n", i, v)
	} 
	// iteration over slices 

	nums := []int{5,10,15,}
	sum := 0
	// without index
	for _, num1 := range nums{
		fmt.Println(num1)
	}
	// with index
	for i, num2 := range nums{
		fmt.Println(i,num2)
	}
	// sum 
	for _,num3 := range nums{
		sum = sum + num3
	}
	fmt.Println(sum)

	//iteration over maps

	m:= map[string]string{
		"first_name" : "Vamshi",
		"last_name" : "Nukathoti",
	}
	
	for key, value := range m{
		fmt.Println(key , value)
	}

	// for only key or value
	// replace k with for value 
	for k := range m{
		fmt.Println(k)
	}

	// iteration over strings , we have to import strings

	for i,c := range "vamshi"{
		// fmt.Println(i,)		// prints unicode so we have to use string
		fmt.Println(i,string(c))
	}
}

/*
ouput :

2 * 0 = 1
2 * 1 = 2
2 * 2 = 4
2 * 3 = 8
2 * 4 = 16
2 * 5 = 32
2 * 6 = 64

5
10
15
0 5
1 10
2 15
30
*/