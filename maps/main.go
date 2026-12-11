package main

import (
	"fmt"
)

func main() {
	fmt.Println("Maps")
	// map literal

	teams := map[string][]string{
		"john" : []string{"mike","tyson","ali"},
		"lesner" :[]string{"broock","cena","reigns"},
	}
	fmt.Println(teams)
	// make keyword with size, but like slices it can grow past by adding key values
	m := make(map[string]string,2)		//length 0 ,size 2  

	// writing a elememt
	m["name"] = "vamshi"
	

	fmt.Println(m)
	// Reading and writing maps
	
	
	
}
