package main

type Store struct {
	users []*User
}

func (s *Store) GetUsers() []User {
	var users []User
	for _, user := range s.users {
		users = append(users, *user)
	}
	return users
}

func (s *Store) CreateUser(user User) {
	s.users = append(s.users, &user)
}

func (s *Store) UpdateUser(id int, user User) {
	for i := range s.users {
		if s.users[i].ID == id {
			s.users[i] = &user
			return
		}
	}
}

func (s *Store) DeleteUser(id int) {
	for i := range s.users {
		if s.users[i].ID == id {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return
		}
	}
}

func (s *Store) GetUserByID(id int) *User {
	for _, user := range s.users {
		if user.ID == id {
			return user
		}
	}
	return nil
}

func (s *Store) GetUsersByMinAge(minAge int) []User {
	var users []User
	for _, user := range s.users {
		if user.Age >= minAge {
			users = append(users, *user)
		}
	}
	return users
}
