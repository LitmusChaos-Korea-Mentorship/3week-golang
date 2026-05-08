package main

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type Store struct {
	users  []User
	nextID int
}

func NewStore() *Store {
	return &Store{nextID: 1}
}

func (s *Store) GetUsers() []User {
	return s.users
}

func (s *Store) GetUserByID(id int) (*User, bool) {
	for i := range s.users {
		if s.users[i].ID == id {
			return &s.users[i], true
		}
	}
	return nil, false
}

func (s *Store) CreateUser(name string, age int, email string) User {
	user := User{
		ID:    s.nextID,
		Name:  name,
		Age:   age,
		Email: email,
	}
	s.nextID++
	s.users = append(s.users, user)
	return user
}

func (s *Store) UpdateUser(id int, name string, age int, email string) (*User, bool) {
	for i := range s.users {
		if s.users[i].ID == id {
			s.users[i].Name = name
			s.users[i].Age = age
			s.users[i].Email = email
			return &s.users[i], true
		}
	}
	return nil, false
}

func (s *Store) DeleteUser(id int) (*User, bool) {
	for i := range s.users {
		if s.users[i].ID == id {
			deleted := s.users[i]
			s.users = append(s.users[:i], s.users[i+1:]...)
			return &deleted, true
		}
	}
	return nil, false
}
