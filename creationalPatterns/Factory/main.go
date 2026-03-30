package main

import "fmt"

type create interface {
	pay(float64)
}

type upi struct{}

func (u *upi) pay(p float64) {
	fmt.Printf("need to pay with upi %v \n", p)

}

type card struct{}

func (c *card) pay(p float64) {
	fmt.Printf("need to pay with card %v \n", p)
}

func paymentGateway(pg string) create {
	switch pg {
	case "upi":
		return &upi{}
	default:
		return &card{}

	}
}

func main() {

	whichPay := paymentGateway("upi")

	whichPay.pay(10000.00)

}
