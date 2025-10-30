package main

import "fmt"

func main() {
	myDataBase := mockDatabase{
		users: make(map[int]User),
	}
	fmt.Println(myDataBase.users)
	myDataService := DataService{
		db: myDataBase,
	}
	user1 := User{id: 1, name: "mammad"}
	user2 := User{id: 2, name: "ali"}
	fmt.Println(myDataService.insertUser(user1))
	fmt.Println(myDataService.insertUser(user1))
	myDataService.insertUser(user2)
	fmt.Println(myDataService.getUser(1))
}
