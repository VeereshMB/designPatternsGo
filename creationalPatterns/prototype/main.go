package main

import "fmt"

type prototype interface {
	clone() prototype
}

type user struct {
	role        string
	permissions []string
	preferences map[string]string
}

func (u *user) clone() *user {

	clone := &user{
		role: u.role,
	}

	//deep copy slice
	clone.permissions = make([]string, len(u.permissions))
	copy(clone.permissions, u.permissions)

	//deep copy map

	clone.preferences = make(map[string]string)

	for k, v := range u.preferences {
		clone.preferences[k] = v
	}

	return clone

}

var defaultUser *user = &user{
	role:        "user",
	permissions: []string{"read"},
	preferences: map[string]string{
		"theme": "light",
	},
}

func main() {

	user1 := defaultUser.clone()
	user1.permissions = append(user1.permissions, "write")
	user1.preferences["theme"] = "black"

	user2 := defaultUser.clone()
	user2.role = "Admin"

	fmt.Println(defaultUser)
	fmt.Println(user1)
	fmt.Println(user2)

}
