package main
import(
	"fmt"
)
// A variadic function is a function that accepts a variable number of arguments.

// using int so it takes only integers ,if any data to be used , use interface
func sum(nums ... int)int{		// nums is default slice so we can iterate
	total := 0
	for _, num := range nums{
		total += num
	}
	return total
}

func main(){
	// 2 ways to use arguments to funcs

	// regular one
	result := sum(5,10,15,20)
	fmt.Println(result)

	// slice , because we used nums slice in func
	nums := []int {5,10,15,20}
	fmt.Println(sum(nums...))		// has to be nums ... 
}