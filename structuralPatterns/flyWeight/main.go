package main

import "fmt"

// flyweight interface
type character interface {
	Display(pos int)
}

// Concrete flyweight
type letter struct {
	char string //intrinsic shared
}

func (l *letter) Display(pos int) {
	fmt.Printf("\n char %s is at position %d \n", l.char, pos)
}

// flyweight factory(important)
type LetterFactory struct {
	cache map[string]character
}

func newLetterfactory() *LetterFactory {
	return &LetterFactory{
		cache: make(map[string]character),
	}
}

func (lf *LetterFactory) GetLetter(char string) character {
	if letter, ok := lf.cache[char]; ok {
		return letter
	}
	letter := letter{char: char}
	lf.cache[char] = &letter
	return &letter
}

func main() {
	factory := newLetterfactory()
	text := "ABABABBAB"
	for i, v := range text {
		letter := factory.GetLetter(string(v))
		letter.Display(i)
	}
}
