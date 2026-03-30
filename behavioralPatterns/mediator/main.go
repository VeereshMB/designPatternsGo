package main

import "fmt"

// mediator interface
type chatMediator interface {
	sendMessage(msg string, user *User)
}

// concrete mediator
type chatRoom struct {
	users []*User
}

func (cr *chatRoom) addUser(user *User) {
	cr.users = append(cr.users, user)
}

func (cr *chatRoom) sendMessage(msg string, sender *User) {
	for _, each := range cr.users {
		if each != sender {
			each.recieve(msg)
		}
	}
}

// colleague
type User struct {
	name string
	room chatMediator
}

func (u *User) send(msg string) {
	fmt.Println(u.name, "sends:", msg)
	u.room.sendMessage(msg, u)
}

func (u *User) recieve(msg string) {
	fmt.Println(u.name, " recieves : ", msg)
}

func main() {
	room := &chatRoom{}

	user1 := &User{name: "Veeresh", room: room}
	user2 := &User{name: "Rahul", room: room}

	room.addUser(user1)
	room.addUser(user2)

	user1.send("Hello")
}
