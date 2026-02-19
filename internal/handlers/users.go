package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// User models
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UsersHandler handles GET /api/users and POST /api/users
func (h *Handler) UsersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listUsers(w, r)
	case http.MethodPost:
		h.createUser(w, r)
	default:
		methodNotAllowed(w)
	}
}

// UserHandler handles GET/PUT/DELETE /api/users/{id}
func (h *Handler) UserHandler(w http.ResponseWriter, r *http.Request) {
	// Skip the login route which also matches /api/users/
	if strings.HasSuffix(r.URL.Path, "/login") {
		h.LoginHandler(w, r)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "invalid user id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getUser(w, r, id)
	case http.MethodPut:
		h.updateUser(w, r, id)
	case http.MethodDelete:
		h.deleteUser(w, r, id)
	default:
		methodNotAllowed(w)
	}
}

// LoginHandler handles POST /api/users/login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	var user User
	var hashedPwd string
	err := h.db.QueryRow(
		`SELECT id, name, email, created_at, password FROM users WHERE email = ?`, req.Email,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt, &hashedPwd)
	if err == sql.ErrNoRows {
		jsonError(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		jsonError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	// Simple plain-text comparison (production should use bcrypt)
	if hashedPwd != req.Password {
		jsonError(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	jsonResponse(w, map[string]interface{}{"message": "login successful", "user": user}, http.StatusOK)
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`SELECT id, name, email, created_at FROM users ORDER BY id`)
	if err != nil {
		jsonError(w, "failed to fetch users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}
	jsonResponse(w, users, http.StatusOK)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		jsonError(w, "name, email, and password are required", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(
		`INSERT INTO users (name, email, password) VALUES (?, ?, ?)`,
		req.Name, req.Email, req.Password,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			jsonError(w, "email already registered", http.StatusConflict)
			return
		}
		jsonError(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	var user User
	h.db.QueryRow(`SELECT id, name, email, created_at FROM users WHERE id = ?`, id).
		Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	jsonResponse(w, user, http.StatusCreated)
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request, id int64) {
	var user User
	err := h.db.QueryRow(`SELECT id, name, email, created_at FROM users WHERE id = ?`, id).
		Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)
	if err == sql.ErrNoRows {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, user, http.StatusOK)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request, id int64) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	_, err := h.db.Exec(`UPDATE users SET name=?, email=? WHERE id=?`, req.Name, req.Email, id)
	if err != nil {
		jsonError(w, "failed to update user", http.StatusInternalServerError)
		return
	}
	h.getUser(w, r, id)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request, id int64) {
	res, err := h.db.Exec(`DELETE FROM users WHERE id=?`, id)
	if err != nil {
		jsonError(w, "failed to delete user", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonError(w, "user not found", http.StatusNotFound)
		return
	}
	jsonResponse(w, map[string]string{"message": "user deleted"}, http.StatusOK)
}
