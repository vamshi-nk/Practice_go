package main

import (
	"fmt"
	"sync"
)

// in golang if multiple goroutines tries to access or modify same resource(ex : files)
// it will create race condition , which  results in the resource get corruption and app crash
// so we use mutex(mutual execution) in geneal as lock
// it let's only one gorotuine at a time to use the resource

// generally place where its use case for ,but we can also intialize in main but not good practice
// general terms mu but we can use anything
type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wg *sync.WaitGroup) {
	defer func() {
		wg.Done()
		p.mu.Unlock()
	}() // func calling
	// locks the increment here ,we also have to unlock every time we use lock immediately defer unlock
	p.mu.Lock()
	p.views += 1
}

func main() {
	post1 := post{views: 0}
	for range 1000 {
		//	post1.inc()
	}
	fmt.Println(post1.views) // 1000, by ascending one after another

	// using goroutine
	var wg sync.WaitGroup
	post2 := post{views: 0}
	for range 1000 {
		wg.Add(1)
		go post2.inc(&wg)
	}
	wg.Wait()
	// without mutex every execution differs the output  956,974,970 etc

	fmt.Println(post2.views)
}
