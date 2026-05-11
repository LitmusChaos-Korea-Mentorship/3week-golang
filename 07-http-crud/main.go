package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func (u User) isOlderThan(age int) bool {
	return u.Age >= age
}

type userRequest struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type Store struct {
	users []User
}

var nextID = 1
var store = Store{users: []User{}}

func (s *Store) addUser(user User) {
	s.users = append(s.users, user)
}

func (s *Store) getUsers(age int) []User {
	var res []User
	for _, user := range s.users {
		if user.isOlderThan(age) {
			res = append(res, user)
		}
	}
	return res
}

func (s *Store) getUserBy(id int) (User, error) {
	for _, user := range s.users {
		if user.ID == id {
			return user, nil
		}
	}
	return User{}, errors.New("user not found")
}

func (s *Store) deleteUser(id int) {
	for i := range s.users {
		if s.users[i].ID == id {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return
		}
	}
}

func main() {
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userByIDHandler)

	fmt.Println("server started: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error:", err)
	}

	//- 전역 변수 대신 `type Store struct`를 만들어 저장소 로직을 메서드로 분리해 보세요.
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getUsers(w, r)
	case http.MethodPost:
		createUser(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func userByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := idFromPath(r.URL.Path)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		getUser(w, id)
	case http.MethodPut:
		updateUser(w, r, id)
	case http.MethodDelete:
		deleteUser(w, id)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	minAge := r.URL.Query().Get("minAge")
	age, err := strconv.Atoi(minAge)
	if err != nil {
		errors.New("invalid minAge query parameter")
	}

	writeJSON(w, http.StatusOK, store.getUsers(age))
}

func getUser(w http.ResponseWriter, id int) {
	if user, err := store.getUserBy(id); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	} else {
		writeJSON(w, http.StatusOK, user)
		return
	}
}

func createUser(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user := User{
		ID:    nextID,
		Name:  req.Name,
		Age:   req.Age,
		Email: req.Email,
	}
	nextID++
	store.addUser(user)

	writeJSON(w, http.StatusCreated, user)
}

func updateUser(w http.ResponseWriter, r *http.Request, id int) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user, err := store.getUserBy(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	user.Name = req.Name
	user.Age = req.Age
	writeJSON(w, http.StatusOK, user)
}

func deleteUser(w http.ResponseWriter, id int) {
	if _, err := store.getUserBy(id); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
	}
	store.deleteUser(id)
}

func decodeUserRequest(w http.ResponseWriter, r *http.Request) (userRequest, bool) {
	defer r.Body.Close()

	var req userRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return userRequest{}, false
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return userRequest{}, false
	}

	if req.Age < 0 {
		writeError(w, http.StatusBadRequest, "age must be greater than or equal to 0")
		return userRequest{}, false
	}

	return req, true
}

func idFromPath(path string) (int, bool) {
	idText := strings.TrimPrefix(path, "/users/")
	if idText == "" || strings.Contains(idText, "/") {
		return 0, false
	}

	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
