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

var nextID = 1

func main() {
	store := &Store{
		users: make([]*User, 0),
	}
	http.HandleFunc("/users", usersHandler(store))
	http.HandleFunc("/users/", userByIDHandler(store))

	fmt.Println("server started: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error:", err)
	}
}

func usersHandler(store *Store) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			minAge := r.URL.Query().Get("minAge")
			if minAge != "" {
				minAgeInt, err := strconv.Atoi(minAge)
				if err != nil {
					writeError(w, http.StatusBadRequest, "invalid minAge")
				}
				getUsersByMinAge(store, w, minAgeInt)
			} else {
				getUsers(store, w)
			}
		case http.MethodPost:
			createUser(store, w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func getUsersByMinAge(store *Store, w http.ResponseWriter, minAge int) {
	users := store.GetUsersByMinAge(minAge)
	writeJSON(w, http.StatusOK, users)
}

func userByIDHandler(store *Store) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idFromPath(r.URL.Path)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid user id")
			return
		}

		switch r.Method {
		case http.MethodGet:
			getUser(store, w, id)
		case http.MethodPut:
			updateUser(store, w, r, id)
		case http.MethodDelete:
			deleteUser(store, w, id)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func getUsers(store *Store, w http.ResponseWriter) {
	users := store.GetUsers()
	writeJSON(w, http.StatusOK, users)
}

func getUser(store *Store, w http.ResponseWriter, id int) {
	user := store.GetUserByID(id)
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func createUser(store *Store, w http.ResponseWriter, r *http.Request) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user := &User{
		ID:    nextID,
		Name:  req.Name,
		Age:   req.Age,
		Email: req.Email,
	}
	nextID++
	store.CreateUser(*user)

	writeJSON(w, http.StatusCreated, user)
}

func updateUser(store *Store, w http.ResponseWriter, r *http.Request, id int) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}

	user := store.GetUserByID(id)
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	user.Name = req.Name
	user.Age = req.Age
	user.Email = req.Email
	store.UpdateUser(id, *user)
	writeJSON(w, http.StatusOK, user)
}

func deleteUser(store *Store, w http.ResponseWriter, id int) {
	user := store.GetUserByID(id)
	if user == nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	store.DeleteUser(id)
	writeJSON(w, http.StatusOK, user)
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
