package main

import "fmt"

type User struct {
	id   int
	name string
}

func (u User) Stringer() string {
	return fmt.Sprintf("id: %v\tname: %v", u.id, u.name)
}

type mockDatabase struct {
	users map[int]User
}

func (md mockDatabase) GetUser(id int) (User, error) {
	user, ok := md.users[id]
	if !ok {
		return User{}, fmt.Errorf("User with %v id not found", id)
	}
	return user, nil
}

func (md mockDatabase) SaveUser(u User) error {
	_, ok := md.users[u.id]
	if ok {
		return fmt.Errorf("user with %v is already on the database", u.id)
	}
	md.users[u.id] = u
	return nil
}
