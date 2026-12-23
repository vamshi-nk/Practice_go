package main

import (
	"fmt"
	"sync"
)

// task simulates a concurrent unit of work.
//
//	We pass `wg` as a pointer (*sync.WaitGroup).
//
// If we passed it by value (without the *), Go would make a copy,
// and the WaitGroup counter would never reach zero, causing a deadlock.
func task(id int, wg *sync.WaitGroup) {
	// defer ensures wg.Done() is called exactly when this function exits,
	// even if the function panics or returns early.
	// It marks the end of *this specific function*, not the whole program).
	defer wg.Done()

	fmt.Println("Doing task: ", id)
}

// in every program where we use waitgroup 3 should be there
// 1. ADD , 2. Wait, 3. Done
// these are in waitgroup type we use by creating intance
func main() {
	// sync is package we  import
	// waitgroup is type , here we are declaring its intance
	var wg sync.WaitGroup

	// 2. ADD & LAUNCH: Iterate 11 times
	for i := range 11 {
		// wg.Add(1) MUST be called in the parent goroutine (main)
		// BEFORE launching the child goroutine. This prevents race conditions
		// where the child (the task func) finishes and calls Done() before Add(1) is executed.
		wg.Add(1)

		// Launch the goroutine, passing the memory address (&) of the WaitGroup.
		go task(i, &wg)
	}

	// 3. WAIT: Block the main goroutine here until the WaitGroup counter reaches 0.
	// Without this, main would exit immediately, killing all background tasks.
	wg.Wait()

	fmt.Println("All tasks completed successfully!")
}
