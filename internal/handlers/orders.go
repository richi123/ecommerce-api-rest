package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Order models
type OrderItem struct {
	ID        int64   `json:"id"`
	OrderID   int64   `json:"order_id"`
	ProductID int64   `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Order struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Status    string      `json:"status"`
	Total     float64     `json:"total"`
	Items     []OrderItem `json:"items"`
	CreatedAt time.Time   `json:"created_at"`
}

type CreateOrderRequest struct {
	UserID int64              `json:"user_id"`
	Items  []OrderItemRequest `json:"items"`
}

type OrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// OrdersHandler handles GET /api/orders and POST /api/orders
func (h *Handler) OrdersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listOrders(w, r)
	case http.MethodPost:
		h.createOrder(w, r)
	default:
		methodNotAllowed(w)
	}
}

// OrderHandler handles GET/PUT/DELETE /api/orders/{id}
func (h *Handler) OrderHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/orders/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		jsonError(w, "invalid order id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getOrder(w, r, id)
	case http.MethodPut:
		h.updateOrderStatus(w, r, id)
	case http.MethodDelete:
		h.deleteOrder(w, r, id)
	default:
		methodNotAllowed(w)
	}
}

func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT id, user_id, status, total, created_at FROM orders ORDER BY id`,
	)
	if err != nil {
		jsonError(w, "failed to fetch orders", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	orders := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			continue
		}
		o.Items = h.fetchOrderItems(o.ID)
		orders = append(orders, o)
	}
	jsonResponse(w, orders, http.StatusOK)
}

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.UserID == 0 || len(req.Items) == 0 {
		jsonError(w, "user_id and items are required", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		jsonError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Calculate total & validate stock
	var total float64
	type itemDetails struct {
		productID int64
		quantity  int
		price     float64
	}
	items := make([]itemDetails, 0, len(req.Items))
	for _, item := range req.Items {
		var price float64
		var stock int
		err := tx.QueryRow(`SELECT price, stock FROM products WHERE id=?`, item.ProductID).
			Scan(&price, &stock)
		if err == sql.ErrNoRows {
			jsonError(w, "product not found", http.StatusNotFound)
			return
		}
		if err != nil {
			jsonError(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if stock < item.Quantity {
			jsonError(w, "insufficient stock for product", http.StatusBadRequest)
			return
		}
		total += price * float64(item.Quantity)
		items = append(items, itemDetails{productID: item.ProductID, quantity: item.Quantity, price: price})
	}

	// Insert order
	res, err := tx.Exec(
		`INSERT INTO orders (user_id, status, total) VALUES (?, 'pending', ?)`,
		req.UserID, total,
	)
	if err != nil {
		jsonError(w, "failed to create order", http.StatusInternalServerError)
		return
	}
	orderID, _ := res.LastInsertId()

	// Insert order items & deduct stock
	for _, item := range items {
		_, err = tx.Exec(
			`INSERT INTO order_items (order_id, product_id, quantity, price) VALUES (?, ?, ?, ?)`,
			orderID, item.productID, item.quantity, item.price,
		)
		if err != nil {
			jsonError(w, "failed to create order items", http.StatusInternalServerError)
			return
		}
		_, err = tx.Exec(
			`UPDATE products SET stock = stock - ? WHERE id=?`,
			item.quantity, item.productID,
		)
		if err != nil {
			jsonError(w, "failed to update stock", http.StatusInternalServerError)
			return
		}
	}

	if err := tx.Commit(); err != nil {
		jsonError(w, "failed to commit order", http.StatusInternalServerError)
		return
	}

	h.getOrder(w, r, orderID)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request, id int64) {
	var o Order
	err := h.db.QueryRow(
		`SELECT id, user_id, status, total, created_at FROM orders WHERE id=?`, id,
	).Scan(&o.ID, &o.UserID, &o.Status, &o.Total, &o.CreatedAt)
	if err == sql.ErrNoRows {
		jsonError(w, "order not found", http.StatusNotFound)
		return
	}
	if err != nil {
		jsonError(w, "internal server error", http.StatusInternalServerError)
		return
	}
	o.Items = h.fetchOrderItems(o.ID)
	jsonResponse(w, o, http.StatusOK)
}

func (h *Handler) updateOrderStatus(w http.ResponseWriter, r *http.Request, id int64) {
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	validStatuses := map[string]bool{"pending": true, "confirmed": true, "shipped": true, "delivered": true, "cancelled": true}
	if !validStatuses[body.Status] {
		jsonError(w, "invalid status", http.StatusBadRequest)
		return
	}
	_, err := h.db.Exec(`UPDATE orders SET status=? WHERE id=?`, body.Status, id)
	if err != nil {
		jsonError(w, "failed to update order", http.StatusInternalServerError)
		return
	}
	h.getOrder(w, r, id)
}

func (h *Handler) deleteOrder(w http.ResponseWriter, r *http.Request, id int64) {
	res, err := h.db.Exec(`DELETE FROM orders WHERE id=?`, id)
	if err != nil {
		jsonError(w, "failed to delete order", http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		jsonError(w, "order not found", http.StatusNotFound)
		return
	}
	jsonResponse(w, map[string]string{"message": "order deleted"}, http.StatusOK)
}

func (h *Handler) fetchOrderItems(orderID int64) []OrderItem {
	rows, err := h.db.Query(
		`SELECT id, order_id, product_id, quantity, price FROM order_items WHERE order_id=?`, orderID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()
	items := []OrderItem{}
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price); err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}
