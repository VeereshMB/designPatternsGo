package main

import "fmt"

// visitor interface
type visitor interface {
	visitCircle(c circle)
	visitRectangle(r rectangle)
}

// elelment interface
type shape interface {
	accept(v visitor)
}

//concrete elements

// circle
type circle struct {
	radius int
}

func (c circle) accept(v visitor) {
	v.visitCircle(c)
}

// rectangle
type rectangle struct {
	width, height int
}

func (c rectangle) accept(v visitor) {
	v.visitRectangle(c)
}

// concrete visitor
type areaVisitor struct {
}

func (a areaVisitor) visitCircle(c circle) {
	fmt.Println("circle area", 3.14*float64(c.radius)*float64(c.radius))
}

func (a areaVisitor) visitRectangle(r rectangle) {
	fmt.Println("rectangle area :", r.width*r.height)
}

func main() {
	shapes := []shape{
		circle{radius: 5},
		rectangle{width: 4, height: 6},
	}
	visitor := areaVisitor{}
	for _, v := range shapes {
		v.accept(visitor)
	}
}
