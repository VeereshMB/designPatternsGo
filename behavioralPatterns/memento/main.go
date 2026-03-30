package main

import "fmt"

//undo sent email

// memento (snapshot)
type emailMemento struct {
	to   string
	body string
	sent bool
}

// originator
type email struct {
	to   string
	body string
	sent bool
}

func (e *email) Compose(to, body string) {
	e.to = to
	e.body = body
	e.sent = false
}

func (e *email) send() {
	e.sent = true
	fmt.Println("email sent to :", e.to)
}

func (e *email) save() emailMemento {
	return emailMemento{
		to:   e.to,
		body: e.body,
		sent: e.sent,
	}
}

func (e *email) restore(m emailMemento) {
	e.to = m.to
	e.body = m.body
	e.sent = m.sent
}

// undo manager
type undoManager struct {
	last emailMemento
}

func (u *undoManager) save(m emailMemento) {
	u.last = m
}

func (u *undoManager) undo(e *email) {
	e.restore(u.last)
	fmt.Println("Undo completed email back to draft")
}

func main() {
	email := &email{}
	undo := &undoManager{}

	email.Compose("boss@company.com", "Important report")
	undo.save(email.save())

	email.send()

	//user presses undo
	undo.undo(email)

	fmt.Println("sent status :", email.sent)
}
