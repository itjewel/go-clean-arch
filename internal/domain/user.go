package domain

type User struct {
	ID   int
	Name string
	Age  int
}

func (u User) GetID() int {
	return u.ID
}
