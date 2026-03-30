package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var once sync.Once

type single struct {
}

var singleInstance *single
var created atomic.Bool

func getInstance(wg *sync.WaitGroup) *single {

	defer wg.Done()

	once.Do(func() {
		fmt.Println("creating single instance now")
		singleInstance = &single{}
		created.Store(true)
	})

	if created.Load() {
		fmt.Println("already created")
	}
	return singleInstance
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go getInstance(&wg)
	}
	wg.Wait()
}
