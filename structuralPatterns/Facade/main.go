package main

import (
	"fmt"
)

//subsystem example(Complex system)

// auth service
type authService struct{}

func (au *authService) authenticateUser(user string) bool {
	fmt.Println("Authenticating user", user)
	return true
}

// Payment service
type payService struct{}

func (ps *payService) pay(amt int) bool {
	fmt.Println("Process payment", amt)
	return true
}

// notification service
type notifyService struct{}

func (ns *notifyService) send(msg string) {
	fmt.Println("Sending notification", msg)
}

// Facade implemetation
type orderFacade struct {
	auth   authService
	pay    payService
	notify notifyService
}

func (of *orderFacade) placeOrder(user string, amt int) {
	if !of.auth.authenticateUser(user) {
		fmt.Println("auth failed")
		return
	}
	if !of.pay.pay(amt) {
		fmt.Println("payment failed")
		return
	}
	of.notify.send("Order Placed successfulyy")
}

func main() {
	order := orderFacade{}
	order.placeOrder("Veeresh", 500000)
}
