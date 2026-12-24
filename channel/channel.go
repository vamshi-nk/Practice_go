package main

import (
	"fmt"
	"time"
)

// channel is the nervous system of golang
// channel is like a one way pipe where throw data in one end and it recieves another end
// there are buffered and unbuffered channel

// when we make chan go release a structure undehood , there are three things in structure
// 1. A lock : it ensures onlu goroutine touches the channel in miliseconds
// 2. A data queue : A tiny line data waits (only in buffered channel)
// 3. A waiting list : a list of goroutines that are "sleep " waiting for data(reciever)

// in unbuffered the size is not specified , if no reciever there,  throws deadlock error
// goroutine A wants sending 10 it goes to channel, see's no one recieving reciving it sleep
// goroutine B comes with a reciver it see goroutine A sleep in waiting list
// The Go Runtime wakes up Goroutine A. They do a direct, instantaneous copy of the data from A to B.
// Both goroutines wake up and continue their work.

// buffered make(chan int, 3) size specified 3
// Under the hood, Go creates a Data Queue (a ring buffer) that can hold 3 items.
// Goroutine A sends 10. It drops 10 into the queue and immediately walks away. It does not go to sleep!
// It can do this up to 3 times.
// If Goroutine A tries to send a 4th item, the queue is full. Now it goes to sleep.
// Goroutine B comes along and receives. It takes an item out of the queue.
// If the queue now has space, it wakes up Goroutine A.

func main() {
	// unbuffered channel
	message := make(chan string)

	// goroutine
	go func() {
		fmt.Println("Worker : I am working...")
		time.Sleep(2 * time.Second)

		// under hood : worker tries to send
		// main isn't ready yet so it goes to sleep
		message <- "work is Done" // insert the data in channel (like pipe)
		fmt.Println("Worker : I sent the message i can exit now.")
	}() // func close

	fmt.Println("Main: I am waiting for worker to finish.")

	// main recieves the message
	// underhood : main goes sleeo until worker sends the message
	// once sent, the the run time wakes up main, copies the string and both continue

	result := <-message
	fmt.Println("Main recieved ->", result)

	fmt.Println("buffered example :")

	number := make(chan int, 2) // size 2 , holds 2 items

	// send data
	// underhood : we drop 10 and 20 into the data queue only possible in buffered channel
	// we do not block , we don't need reciever yet
	number <- 10
	number <- 20
	fmt.Println("I put the 10 and 20 into mailbox. i can keep working1") // unbuffered exits or stops

	// recieve the data
	// underhood : we pull out 10 first out of the queue
	first := <-number
	fmt.Println("Main : got -> ", first)

	// now Second
	second := <-number
	fmt.Println("Main : got -> ", second)
}

/*	output unbuffered
Main: I am waiting for worker to finish.
Worker : I am working...
Worker : I sent the message i can exit now.
Main recieved -> work is Done


buffered example :
I put the 10 and 20 into mailbox. i can keep working1
Main : got ->  10
Main : got ->  20
*/
