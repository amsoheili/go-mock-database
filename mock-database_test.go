package main

import (
	"testing"
)

func TestInsertMockDatabase(t *testing.T) {
	myDatabase := mockDatabase{
		users: make(map[int]User),
	}
	mammad := User{
		id:   1,
		name: "mammad",
	}

	myDataService := DataService{
		db: myDatabase,
	}

	myDataService.insertUser(mammad)

	_, error := myDataService.getUser(1)

	if error != nil {
		t.Errorf("mammad with the id of %v was not found", mammad.id)
	}
}
