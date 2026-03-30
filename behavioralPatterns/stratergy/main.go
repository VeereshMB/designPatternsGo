package main

import "fmt"

// stratergy interface
type paymentStratergy interface {
	Pay(amt int)
}

// concrete stratergies
type cardPayment struct {
}

func (cp *cardPayment) Pay(amt int) {
	fmt.Printf("\n paid the amt %d \n", amt)
}

type upiPayment struct {
}

func (up *upiPayment) Pay(amt int) {
	fmt.Printf("\n paid the amt %d \n", amt)
}

// context
type paymentProcessor struct {
	stratergy paymentStratergy
}

func (pp *paymentProcessor) setStratergy(s paymentStratergy) {
	pp.stratergy = s
}

func (pp *paymentProcessor) Pay(amt int) {
	pp.stratergy.Pay(amt)
}

func main() {
	processor := &paymentProcessor{}

	processor.setStratergy(&cardPayment{})
	processor.Pay(500)

	processor.setStratergy(&upiPayment{})
	processor.Pay(1000)
}

//follows opne closed principle
