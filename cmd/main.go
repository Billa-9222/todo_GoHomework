package main

import (
	"todoGo/internal/user"
)

func main(){
	user.CreateUser("Sarah", 22)
	user.CreateUser("Ali", 14)
	user.UpdateUser(1, "Lisa")
	user.DeleteUser(2)
	user.ReadUser()
}