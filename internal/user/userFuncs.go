package user

import "fmt"

var users = make(map[int64]User)

var nextID int64 = 1

func CreateUser(name string, age int) {
	user := User{
		ID:   int(nextID),
		Name: name,
		Age:  age,
	}

	users[int64(user.ID)] = user
	nextID++
}

func ReadUser() {
	for _, i := range users {
		fmt.Println(i)
	}
}

func UpdateUser(id int64, newName string) {
	user, exists := users[id]

	if !exists {
		fmt.Println("User not found")
		return 
	}
	user.ChangeName(newName)
	users[id]= user
}

func DeleteUser(id int64) {
	_, exists := users[id]

	if !exists {
		fmt.Println("User not found")
		return 
	}
	delete(users, id)
}