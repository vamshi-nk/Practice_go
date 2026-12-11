package main
import (
	"fmt"
)

func main(){
	i,j := 20,40
	
	p := &i			// p is pointing the value of i , uses & for this
	fmt.Println(*p)	// read i value  through pointer, uses *
	*p = 25			// set new i value through the pointer
	fmt.Println(i)	// new i value

	ptr := &j
	fmt.Println(ptr)	// prints the adress of value
	fmt.Println(*ptr)	// prints the value
	*ptr = *ptr /10		// dividison of j using pointer
	fmt.Println(j)	// new j value
}