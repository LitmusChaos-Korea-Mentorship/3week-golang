package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitempty"`
}

type userRequest struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitempty"`
}

type Store struct {
	users  []User
	nextID int
}

func (s *Store) GetAll(minAge int) []User {
	if minAge <= 0 {
		return s.users
	}
	var filtered []User
	for _, u := range s.users {
		if u.Age >= minAge {
			filtered = append(filtered, u)
		}
	}
	if filtered == nil {
		return []User{}
	}
	return filtered
}

func (s *Store) GetByID(id int) (User, bool) {
	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}
	return User{}, false
}

func (s *Store) Create(req userRequest) User {
	user := User{
		ID:    s.nextID,
		Name:  req.Name,
		Age:   req.Age,
		Email: req.Email,
	}
	s.nextID++
	s.users = append(s.users, user)
	return user
}

func (s *Store) Update(id int, req userRequest) (User, bool) {
	for i := range s.users {
		if s.users[i].ID == id {
			s.users[i].Name = req.Name
			s.users[i].Age = req.Age
			s.users[i].Email = req.Email
			return s.users[i], true
		}
	}
	return User{}, false
}

func (s *Store) Delete(id int) (User, bool) {
	for i := range s.users {
		if s.users[i].ID == id {
			deleted := s.users[i]
			s.users = append(s.users[:i], s.users[i+1:]...)
			return deleted, true
		}
	}
	return User{}, false
}

var store = &Store{
	users:  []User{},
	nextID: 1,
}

func main() {
	http.HandleFunc("/users", usersHandler)
	http.HandleFunc("/users/", userByIDHandler)

	fmt.Println("server started: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error:", err)
	}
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
	minAgeStr := r.URL.Query().Get("minAge")
	minAge := 0
	if minAgeStr != "" {
		parsed, err := strconv.Atoi(minAgeStr)
		if err == nil {
			minAge = parsed
		}
	}
	writeJSON(w, http.StatusOK, store.GetAll(minAge))
}

func getUser(w http.ResponseWriter, id int) {
	user, ok := store.GetByID(id)
	if ok {
		writeJSON(w, http.StatusOK, user)
		return
	}
	writeError(w, http.StatusNotFound, "user not found")
}

func createUser(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user := store.Create(req)
	writeJSON(w, http.StatusCreated, user)
}

func updateUser(w http.ResponseWriter, r *http.Request, id int) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user, found := store.Update(id, req)
	if found {
		writeJSON(w, http.StatusOK, user)
		return
	}

	writeError(w, http.StatusNotFound, "user not found")
}

func deleteUser(w http.ResponseWriter, id int) {
	deleted, found := store.Delete(id)
	if found {
		writeJSON(w, http.StatusOK, deleted)
		return
	}

	writeError(w, http.StatusNotFound, "user not found")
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
