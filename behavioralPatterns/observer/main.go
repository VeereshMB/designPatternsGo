package main

import (
	"fmt"
	"sync"
)

// Pubisher
type newsPublisher struct {
	subScribers []chan string
}

func (np *newsPublisher) Subdcribe() chan string {
	ch := make(chan string)
	np.subScribers = append(np.subScribers, ch)
	return ch
}

func (np *newsPublisher) Publish(news string) {
	for _, v := range np.subScribers {
		v <- news
	}
}

// subscribers
func mobileSubscriber(name string, ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	news := <-ch
	fmt.Printf("\n %s recieved %s \n", name, news)
}

func main() {
	publisher := &newsPublisher{}

	user1 := publisher.Subdcribe()
	user2 := publisher.Subdcribe()

	var wg sync.WaitGroup
	wg.Add(2)

	go mobileSubscriber("Veeresh", user1, &wg)
	go mobileSubscriber("Rahul", user2, &wg)

	publisher.Publish("\n go channels are awesome \n")

	wg.Wait()
}
