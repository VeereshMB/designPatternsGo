package main

import "fmt"

// Protection proxy
// subject interface
type dataBase interface {
	Query(query string)
}

// real object
type realDB struct {
}

func (rd *realDB) Query(query string) {
	fmt.Println("Executing query", query)
}

// proxy
type dbProxy struct {
	db      realDB
	isAdmin bool
}

func (dp *dbProxy) Query(query string) {
	if !dp.isAdmin {
		fmt.Println("Access denied")
		return
	}
	fmt.Println("Access granted")
	dp.db.Query(query)
}

func main() {
	userDB := dbProxy{isAdmin: false}
	adminDB := dbProxy{isAdmin: true}

	userDB.Query("SELECT * FROM USERS")
	adminDB.Query("SELECT * FROM USERS")
}
