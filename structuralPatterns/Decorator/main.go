package main

import "fmt"

// Component interface
type notifier interface {
	send(msg string)
}

// Concrete component
type emailNotifier struct {
}

func (en *emailNotifier) send(msg string) {
	fmt.Println("Email sent", msg)
}

// Base decorator
type notifierDecorator struct {
	wrappe notifier
}

// Concrete Decorators
// logging decorators
type loggingDecorator struct {
	notifierDecorator
}

func (ld *loggingDecorator) send(msg string) {
	fmt.Println("log: sending notification")
	ld.wrappe.send(msg)
}

// Retry decorator
type retryDecorator struct {
	notifierDecorator
}

func (rd *retryDecorator) send(msg string) {
	fmt.Println("Retrying again")
	rd.wrappe.send(msg)
}

func main() {
	email := emailNotifier{}
	withLogging := &loggingDecorator{
		notifierDecorator{wrappe: &email},
	}
	withRetryandLogging := &retryDecorator{
		notifierDecorator{wrappe: withLogging},
	}
	withRetryandLogging.send("Heloo Decorator")
}

/***
Client
 ↓
RetryDecorator
 ↓
LoggingDecorator
 ↓
EmailNotifier
***/

//follows opne closed principle
