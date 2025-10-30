package main

type DataService struct {
	db mockDatabase
}

func (d DataService) insertUser(u User) error {
	return d.db.SaveUser(u)
}

func (d DataService) getUser(id int) (User, error) {
	return d.db.GetUser(id)
}
