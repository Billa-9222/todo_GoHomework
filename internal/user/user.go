package user

type User struct{
	ID int
	Name string
	Age int
}

func (u *User) ChangeName(newName string){
	u.Name = newName
}