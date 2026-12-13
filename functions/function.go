package main

import (
	"fmt"
)

// basic function
func add(a, b int) int {
	return a + b
}

// multiple return func
func greetLang() (string, string, string) {
	return "Hello", "Namaste", "Namaskaram"
}

func main() {
	result := add(10, 20)
	fmt.Println(result)

	// multiple return func code
	english_lang1, hindi_lang2, telugu_lang3 := greetLang()
	var (
		choice int
		name   string
	)
	fmt.Println("Enter your name : ")
	fmt.Scan(&name)
	// multiline strings uses `` backticks
	fmt.Println(`

	Enter your language : 
	1. English	: 
	2. Hindi	:  
	3. Telugu	: 
	
	`)
	fmt.Scan(&choice)
	switch choice {
	case 1:
		fmt.Println(english_lang1, name)
	case 2:
		fmt.Println(hindi_lang2, name)
	case 3:
		fmt.Println(telugu_lang3, name)
	default:
		fmt.Println("Invalid choice", name)
	}

}
