package main

import (
	"fmt"
	"time"
)

func task(id int) {
	fmt.Println("doing task", id)
}

func main() {
	for i := 0; i <= 10; i++ {
		// this will print as normal blocking way like ascending like 0,1,2,3 till 10
		//	task(i)

		// by adding go keyword we're assining this to go routine
		// go routine uses go threads at go runtime to do task concurrently or simultaneously
		// here are 10 tasks ,go will not use 10 os threads which one thread as 1mb and cpu heavy
		//
		go task(i)
	}

	// main func also a goroutine by default so it starts parallel with go task
	// but here main func is small and gotask has 10 so the main func finishes first ans ends the program
	// that's why we're using sleep to delay main func
	// but using is not professional way we have to use wait group

	time.Sleep(time.Second * 2)
}

/*

output :

doing task 10
doing task 4
doing task 5
doing task 6
doing task 7
doing task 8
doing task 9
doing task 2
doing task 1
doing task 0
doing task 3

*/
