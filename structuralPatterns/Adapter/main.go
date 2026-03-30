package main

import "fmt"

// our interface
type paymentProcessor interface {
	pay(amt int)
}

// third party consider razorpay and it has makepay method which is not compatible
// with our interface
type razorpay struct{}

func (rp *razorpay) makepay(amt int) {
	fmt.Printf("amt paid with razorpay %d \n", amt)
}

// adapter :-
type adapter struct {
	rpAdapt *razorpay
}

func (rpa *adapter) pay(amt int) {
	rpa.rpAdapt.makepay(amt)
}

// client code
func processPayment(p paymentProcessor, amt int) {
	p.pay(amt)
}

func main() {
	var amt int

	fmt.Print("enter the amt you are paying ")
	fmt.Scanln(&amt)

	//third party object
	rp := &razorpay{}

	//adapt it
	adpt := &adapter{rpAdapt: rp}

	// client uses interface, unaware of razorpay
	processPayment(adpt, amt)
}
