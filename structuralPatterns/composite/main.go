package main

import "fmt"

// 1 . Composite interface
type fileSystemItem interface {
	Size() int
}

// 2. leaf
type file struct {
	name string
	size int
}

func (f *file) Size() int {
	return f.size
}

// 3 . Composite
type folder struct {
	name  string
	items []fileSystemItem
}

func (f *folder) add(item fileSystemItem) {
	f.items = append(f.items, item)
}

func (f *folder) Size() int {
	total := 0
	for _, v := range f.items {
		total += v.Size()
	}
	return total
}

func main() {
	file1 := &file{name: "abc", size: 40}
	file2 := &file{name: "def", size: 100}

	subFolder := &folder{name: "sub folder"}
	subFolder.add(file1)

	root := &folder{name: "root"}
	root.add(subFolder)
	root.add(file2)

	fmt.Println("Total size", root.Size())
}

//Composite Pattern lets you treat individual objects and groups of objects uniformly.
//Handle one object and a collection of objects in the same way.
// Composite Pattern is built using composition, composition :- putting one struct inside another to reuse behavior
