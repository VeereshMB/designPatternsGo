package main

import "fmt"

// Command interface
type Command interface {
	Execute()
}

// Reciever (Real worker)
type Light struct{}

func (l *Light) on() {
	fmt.Println("light on")
}

func (l *Light) off() {
	fmt.Println("light off")
}

// concrete commands
type lightOnCommand struct {
	light Light
}

func (lc *lightOnCommand) Execute() {
	lc.light.on()
}

type lightOffCommand struct {
	light Light
}

func (lc *lightOffCommand) Execute() {
	lc.light.off()
}

// invoker
type remoteControl struct {
	command Command
}

func (rc *remoteControl) setCommand(c Command) {
	rc.command = c
}

func (rc *remoteControl) Pressbutton() {
	rc.command.Execute()
}

func main() {
	light := Light{}

	onCommand := lightOnCommand{light: light}
	offCommand := lightOffCommand{light: light}

	remote := &remoteControl{}

	remote.setCommand(&onCommand)
	remote.Pressbutton()

	remote.setCommand(&offCommand)
	remote.Pressbutton()
}
