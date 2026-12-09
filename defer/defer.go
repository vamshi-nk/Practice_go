package main
import(
	"fmt"
)

func main(){
	// defer also a keyword outputs the value end of the program
	// it uses a stack moat first in last out
	defer fmt.Println("World")
	
	// this will be printed  2nd last
	defer fmt.Println("Vamshi")

	fmt.Println("Hello")

	fmt.Println("Counting")

	for i := 0;i<10;i++{
		defer fmt.Println(i)
	}
	fmt.Println("Done")
}
/*
	1 output :

	Hello
	Vamshi
	World

	2 output :
	Counting
	Done
	9
	8
	7
	6
	5
	4
	3
	2
	1
	0
*/