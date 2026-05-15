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
	Email string `json:"email"`
}

type userRequest struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

type Store struct {
	users    []User
	totalCnt int
}

func NewStore() *Store {
	return &Store{
		users:    []User{},
		totalCnt: 0,
	}
}

func (s *Store) getAllUser(minAge int) []User {
	var filtered []User

	for _, user := range s.users {
		if user.Age >= minAge {
			filtered = append(filtered, user)
		}
	}

	return filtered
}

func (s *Store) getUserByUserId(id int) (User, bool) {
	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}

	return User{}, false
}

func (s *Store) Create(req userRequest) User {
	s.totalCnt++

	user := User{
		ID:    s.totalCnt,
		Name:  req.Name,
		Age:   req.Age,
		Email: req.Email,
	}

	s.users = append(s.users, user)

	return user
}

func (s *Store) Update(
	id int,
	req userRequest,
) (User, bool) {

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

			s.users = append(
				s.users[:i],
				s.users[i+1:]...,
			)

			return deleted, true
		}
	}

	return User{}, false
}

func main() {
	store := NewStore()

	http.HandleFunc(
		"/users",
		usersHandler(store),
	)

	http.HandleFunc(
		"/users/",
		userByIDHandler(store),
	)

	fmt.Println(
		"server started: http://localhost:8080",
	)

	http.ListenAndServe(":8080", nil)
}

func usersHandler(
	store *Store,
) http.HandlerFunc {

	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		switch r.Method {

		case http.MethodGet:
			getUsers(
				w,
				r,
				store,
			)

		case http.MethodPost:
			createUser(
				w,
				r,
				store,
			)

		default:
			writeError(
				w,
				http.StatusMethodNotAllowed,
				"method not allowed",
			)
		}
	}
}

func userByIDHandler(
	store *Store,
) http.HandlerFunc {

	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		id, ok := idFromPath(
			r.URL.Path,
		)

		if !ok {
			writeError(
				w,
				http.StatusBadRequest,
				"invalid user id",
			)
			return
		}

		switch r.Method {

		case http.MethodGet:
			getUser(
				w,
				store,
				id,
			)

		case http.MethodPut:
			updateUser(
				w,
				r,
				store,
				id,
			)

		case http.MethodDelete:
			deleteUser(
				w,
				store,
				id,
			)

		default:
			writeError(
				w,
				http.StatusMethodNotAllowed,
				"method not allowed",
			)
		}
	}
}

func getUsers(
	w http.ResponseWriter,
	r *http.Request,
	store *Store,
) {

	minAge := 0

	if value := r.URL.Query().Get("minAge"); value != "" {

		parsed, err := strconv.Atoi(value)

		if err == nil {
			minAge = parsed
		}
	}

	users := store.getAllUser(minAge)

	writeJSON(
		w,
		http.StatusOK,
		users,
	)
}

func getUser(
	w http.ResponseWriter,
	store *Store,
	id int,
) {

	user, ok := store.getUserByUserId(id)

	if !ok {
		writeError(
			w,
			http.StatusNotFound,
			"user not found",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		user,
	)
}

func createUser(
	w http.ResponseWriter,
	r *http.Request,
	store *Store,
) {

	req, ok := decodeUserRequest(
		w,
		r,
	)

	if !ok {
		return
	}

	user := store.Create(req)

	writeJSON(
		w,
		http.StatusCreated,
		user,
	)
}

func updateUser(
	w http.ResponseWriter,
	r *http.Request,
	store *Store,
	id int,
) {

	req, ok := decodeUserRequest(
		w,
		r,
	)

	if !ok {
		return
	}

	user, found := store.Update(
		id,
		req,
	)

	if !found {
		writeError(
			w,
			http.StatusNotFound,
			"user not found",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		user,
	)
}

func deleteUser(
	w http.ResponseWriter,
	store *Store,
	id int,
) {

	user, found := store.Delete(id)

	if !found {
		writeError(
			w,
			http.StatusNotFound,
			"user not found",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		user,
	)
}

func decodeUserRequest(
	w http.ResponseWriter,
	r *http.Request,
) (userRequest, bool) {

	defer r.Body.Close()

	var req userRequest

	if err := json.NewDecoder(
		r.Body,
	).Decode(&req); err != nil {

		writeError(
			w,
			http.StatusBadRequest,
			"invalid json body",
		)

		return userRequest{}, false
	}

	if strings.TrimSpace(req.Name) == "" {

		writeError(
			w,
			http.StatusBadRequest,
			"name required",
		)

		return userRequest{}, false
	}

	return req, true
}

func idFromPath(
	path string,
) (int, bool) {

	idText := strings.TrimPrefix(
		path,
		"/users/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil || id <= 0 {
		return 0, false
	}

	return id, true
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(status)

	json.NewEncoder(w).Encode(
		value,
	)
}

func writeError(
	w http.ResponseWriter,
	status int,
	message string,
) {

	writeJSON(
		w,
		status,
		map[string]string{
			"error": message,
		},
	)
}