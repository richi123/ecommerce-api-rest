package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Product models
type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

// ProductsHandler handles GET /api/products and POST /api/products
func (h *Handler) ProductsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listProducts(w, r)
	case http.MethodPost:
		h.createProduct(w, r)
	default:
		methodNotAllowed(w)
	}
}

// ProductHandler handles GET/PUT/DELETE /api/products/{id}
func (h *Handler) ProductHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "invalid product id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getProduct(w, r, id)
	case http.MethodPut:
		h.updateProduct(w, r, id)
	case http.MethodDelete:
		h.deleteProduct(w, r, id)
	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT id, name, description, price, stock, created_at FROM products ORDER BY id`,
	)
	if err != nil {
		jsonError(w, "failed to fetch products", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			continue
		}
		products = append(products, p)
	}
	jsonResponse(w, products, http.StatusOK)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Price < 0 {
		jsonError(w, "name is required and price must be >= 0", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(
		`INSERT INTO products (name, description, price, stock) VALUES (?, ?, ?, ?)`,
		req.Name, req.Description, req.Price, req.Stock,
	)
	if err != nil {
		jsonError(w, "failed to create product", http.StatusInternalServerError)
		return
	}
	id, _ := result.LastInsertId()
	var p Product
	h.db.QueryRow(`SELECT id, name, description, price, stock, created_at FROM products WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt)
	jsonResponse(w, p, http.StatusCreated)
}

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request, id int64) {
	var p Product
	err := h.db.QueryRow(
		`SELECT id, name, description, price, stock, created_at FROM products WHERE id=?`, id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock, &p.CreatedAt)
	if err == sql.ErrNoRows {
		jsonError(w, "product not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	jsonResponse(w, p, http.StatusOK)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request, id int64) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	_, err := h.db.Exec(
		`UPDATE products SET name=?, description=?, price=?, stock=? WHERE id=?`,
		req.Name, req.Description, req.Price, req.Stock, id,
	)
	if err != nil {
		jsonError(w, "failed to update product", http.StatusInternalServerError)
		return
	}
	h.getProduct(w, r, id)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request, id int64) {
	res, err := h.db.Exec(`DELETE FROM products WHERE id=?`, id)
	if err != nil {
		jsonError(w, "failed to delete product", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonError(w, "product not found", http.StatusNotFound)
		return
	}
	jsonResponse(w, map[string]string{"message": "product deleted"}, http.StatusOK)
}
