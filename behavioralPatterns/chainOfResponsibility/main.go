package main

import "fmt"

//http middlewre style

// handler interface
type Handler interface {
	SetNext(handler Handler)
	Handle(req string)
}

// base handler
type baseHandler struct {
	next Handler
}

func (b *baseHandler) SetNext(handler Handler) {
	b.next = handler
}

func (b *baseHandler) callNext(req string) {
	if b.next != nil {
		b.next.Handle(req)
	}
}

//Concrete handlers

// auth handler
type authHandler struct {
	baseHandler
}

func (ah *authHandler) Handle(req string) {
	fmt.Println("auth check")
	ah.callNext(req)
}

// log handler
type logHandler struct {
	baseHandler
}

func (ah *logHandler) Handle(req string) {
	fmt.Println("auth check")
	ah.callNext(req)
}

// final buisiness logic
type buisinessHandler struct {
	baseHandler
}

func (bh *baseHandler) Handle(req string) {
	fmt.Println("Handling buisiness logic :", req)
}

func main() {
	auth := &authHandler{}
	log := &logHandler{}
	business := &buisinessHandler{}

	auth.SetNext(log)
	log.SetNext(business)

	auth.Handle("Create order")
}
