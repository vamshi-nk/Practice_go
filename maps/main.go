package main

import (
	"fmt"
	"maps"
)

func main() {
	fmt.Println("Maps")
	// with make func used for intilizing size, in map no length like slice

	m := make(map[string]string, 2) //length 0 ,size 2

	// setting an elememt
	m["name"] = "vamshi"
	m["animal"] = "lion"
	fmt.Println(len(m)) // size 2

	m["fruits"] = "banana"
	fmt.Println(len(m)) // size 3 just as slice , map can be past the intialized size

	// reading map element
	fmt.Println(m["name"])
	fmt.Println(m["fruits"])

	// delete map key or element
	m["greeting"] = "Hello"
	delete(m, "greeting")      // syntax delete func key , value . here string others can be any data type
	fmt.Println(m["greeting"]) // prints empty string . if not like this to fully delete use clear() but it delete's full map

	// if the element or key doesn't exist it will ouput zero value
	// for string its nil , for int it's 0 and so on
	fmt.Println(m["vegetables"]) // empty string doesn't show any thing

	clear(m) // delete's full map
	fmt.Println(m)

	// new map
	n := make(map[string]int)
	n["bikes"] = 10

	fmt.Println(n["bikes"]) //10
	fmt.Println(n["car"])   // 0	doesn't exist

	// how to check if its exist use ok idiom

	// ok idiom
	value, ok := n["car"]		// we can _ replacing value if not required
	if ok {
		fmt.Println("Ok")
		fmt.Println("Value : ", value)
	} else {
		fmt.Println("Not ok")
	}

	// map literals without make func

	a := map[string]int{

		"Apples":  20,
		"Mangoes": 10,
		"Oranges": 30,
	}
	fmt.Println(a)

	//maps comparison , just like slice we cannot use == , like in slices we use slice.Equal() func
	// in maps its maps.Equal() fun

	b := map[string]int{
		"Vivo" : 20, "Oppo" : 10,
	}

	c := map[string]int{
		"Vivo" : 20, "Oppo" : 10,
	}

	d := map[string]int{"Apples" : 20, "Mangoes" : 10}
	
	fmt.Println(maps.Equal(b,c))	// prints true

	fmt.Println(b,c,d)
	// compilation error doesn't run the program

	//fmt.Println(maps.Equal(c,d))
}
