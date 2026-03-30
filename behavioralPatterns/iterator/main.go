package main

import "fmt"

//custom iterator

// iterator interface
type iterator interface {
	hasNext() bool
	next() string
}

// collection
type namesCollection struct {
	names []string
}

// concrete iterator
type nameIterator struct {
	names []string
	index int
}

func (n *nameIterator) hasNext() bool {
	return n.index < len(n.names)
}

func (n *nameIterator) next() string {
	val := n.names[n.index]
	n.index++
	return val
}

// method to create iterator
func (c *namesCollection) createIterator() iterator {
	return &nameIterator{
		names: c.names,
		index: 0,
	}
}

func main() {
	collection := &namesCollection{
		names: []string{"Veeresh", "Rahul", "Pavan"},
	}
	it := collection.createIterator()

	for it.hasNext() {
		fmt.Println(it.next())
	}
}
