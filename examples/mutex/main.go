package main

// Command mutex runs the Chapter 2 bakery lock with concurrent goroutines.

import (
	"fmt"
	"os"
	"sync"

	mutex "github.com/davidhuangdw/art_of_multiprocessor_programming/ch02_mutex"
)

func main() {
	const (
		n   = 4
		per = 10000
	)

	lock := mutex.NewBakery(n)

	var (
		counter int
		wg      sync.WaitGroup
	)
	wg.Add(n)
	for g := 0; g < n; g++ {
		go func(g int) {
			defer wg.Done()
			for i := 0; i < per; i++ {
				lock.Lock(g)
				counter++
				lock.Unlock(g)
			}
		}(g)
	}
	wg.Wait()

	fmt.Printf("threads=%d increments-each=%d counter=%d expected=%d\n",
		n, per, counter, n*per)
	if counter != n*per {
		fmt.Println("FAIL: lost updates")
		os.Exit(1)
	}
	fmt.Println("OK: no lost updates")
}
