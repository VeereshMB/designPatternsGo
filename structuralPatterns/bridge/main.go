package main

import "fmt"

// implementation interface
type renderer interface {
	renderCircle(radius int)
}

// concrete implementations
type vectorRenderer struct{}

func (v *vectorRenderer) renderCircle(radius int) {
	fmt.Printf("\n Drawing the circle with the radius %d \n", radius)
}

type rasterRenderer struct{}

func (r *rasterRenderer) renderCircle(radius int) {
	fmt.Printf("\n Drawing the circle as pixels with the radius %d \n", radius)
}

// Abstraction
type shape interface {
	Draw()
}

// refined abstraction
type circle struct {
	renderer renderer
	radius   int
}

func (c *circle) Draw() {
	c.renderer.renderCircle(c.radius)
}

/***
📌 Shape doesn’t know HOW rendering happens
📌 Renderer can change independently
***/

func main() {
	vector := vectorRenderer{}
	raster := rasterRenderer{}

	c1 := circle{renderer: &vector, radius: 5}
	c2 := circle{renderer: &raster, radius: 10}

	c1.Draw()
	c2.Draw()

}

//where bridge is happening
/***
Shape  ─────▶ Renderer
  │             │
Circle      Vector / Raster
***/
