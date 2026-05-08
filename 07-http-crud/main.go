package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
)

type userRequest struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func main() {
	store := NewStore()

	http.HandleFunc("/users", usersHandler(store))
	http.HandleFunc("/users/", userByIDHandler(store))

	fmt.Println("server started: http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("server error:", err)
	}
}

func usersHandler(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getUsers(w, r, s)
		case http.MethodPost:
			createUser(w, r, s)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func userByIDHandler(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idFromPath(r.URL.Path)
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid user id")
			return
		}

		switch r.Method {
		case http.MethodGet:
			getUser(w, id, s)
		case http.MethodPut:
			updateUser(w, r, id, s)
		case http.MethodDelete:
			deleteUser(w, id, s)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func getUsers(w http.ResponseWriter, r *http.Request, s *Store) {
	query := r.URL.Query()
	if len(query) == 0 {
		writeJSON(w, http.StatusOK, s.GetUsers())
		return
	}

	for key := range query {
		if key != "minAge" {
			writeError(w, http.StatusBadRequest, "unknown query parameter: "+key)
			return
		}
	}

	if len(query["minAge"]) > 1 {
		writeError(w, http.StatusBadRequest, "minAge must not be duplicated")
		return
	}

	minAgeStr := query.Get("minAge")

	minAge, err := strconv.Atoi(minAgeStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "minAge must be a number")
		return
	}
	if minAge < 0 {
		writeError(w, http.StatusBadRequest, "minAge must be greater than or equal to 0")
		return
	}

	result := []User{}
	for _, u := range s.GetUsers() {
		if u.Age >= minAge {
			result = append(result, u)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

func getUser(w http.ResponseWriter, id int, s *Store) {
	user, ok := s.GetUserByID(id)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func createUser(w http.ResponseWriter, r *http.Request, s *Store) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}
	user := s.CreateUser(req.Name, req.Age, req.Email)
	writeJSON(w, http.StatusCreated, user)
}

func updateUser(w http.ResponseWriter, r *http.Request, id int, s *Store) {
	req, ok := decodeUserRequest(w, r)
	if !ok {
		return
	}
	user, ok := s.UpdateUser(id, req.Name, req.Age, req.Email)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func deleteUser(w http.ResponseWriter, id int, s *Store) {
	user, ok := s.DeleteUser(id)
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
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

	if strings.TrimSpace(req.Email) == "" {
		writeError(w, http.StatusBadRequest, "email is required")
		return userRequest{}, false
	}

	if _, err := mail.ParseAddress(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, "invalid email format")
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
