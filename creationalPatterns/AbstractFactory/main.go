package main

import "fmt"

// product interfaces
type logger interface {
	Log(msg string)
}

type dataBase interface {
	connect() string
}

//concrete products
// 1. dev

type devLogger struct {
}

func (dl *devLogger) Log(msg string) {
	fmt.Println("dev log", msg)
}

type devDB struct{}

func (ddb *devDB) connect() string {
	return "connected to dev"
}

// smilary 2. prod
type prodLogger struct {
}

func (pl *prodLogger) Log(msg string) {
	fmt.Println("prod log", msg)
}

type prodDB struct{}

func (pdb *prodDB) connect() string {
	return "connected to production"
}

// Abstract factory interface
type AppFactoty interface {
	CreateLogger() logger
	CreateDatabase() dataBase
}

// This defines what family looks like

// concrete factories :-
type devFactory struct{}

func (d *devFactory) CreateLogger() logger {
	return &devLogger{}
}

func (d *devFactory) CreateDatabase() dataBase {
	return &devDB{}
}

// similary prod factory struct
type prodFactory struct{}

func (p *prodFactory) CreateLogger() logger {
	return &prodLogger{}
}

func (p *prodFactory) CreateDatabase() dataBase {
	return &prodDB{}
}

//client code (business logic)

func startApp(factory AppFactoty) {
	logger := factory.CreateLogger()
	db := factory.CreateDatabase()

	logger.Log("App starting")
	fmt.Println(db.connect())
}

func main() {
	var factory AppFactoty
	env := "prod"
	if env == "dev" {
		factory = &devFactory{}
	} else {
		factory = &prodFactory{}
	}
	startApp(factory)
}
