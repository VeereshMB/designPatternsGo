package main

import (
	"fmt"
)

// state interface
type orderState interface {
	Next(o *Order)
	Status() string
}

// context
type Order struct {
	state orderState
}

func (o *Order) setState(s orderState) {
	o.state = s
}

func (o *Order) Next() {
	o.state.Next(o)
}

func (o *Order) status() string {
	return o.state.Status()
}

// concrete class
// created
type createdState struct{}

func (c *createdState) Next(o *Order) {
	o.setState(&PaidState{})
}

func (c createdState) Status() string {
	return "created"
}

// created
type PaidState struct{}

func (p *PaidState) Next(o *Order) {
	o.setState(&shippedState{})
}

func (p PaidState) Status() string {
	return "Paid"
}

// shipped state
type shippedState struct{}

func (p *shippedState) Next(o *Order) {
	fmt.Println("Already shipped cannot move further")
}

func (p shippedState) Status() string {
	return "shipped"
}

func main() {
	order := &Order{state: &createdState{}}

	fmt.Println(order.status())

	order.Next()
	fmt.Println(order.status())

	order.Next()
	fmt.Println(order.status())

	order.Next()
}
