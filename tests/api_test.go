package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"ecommerce/internal/database"
	"ecommerce/internal/handlers"
	"ecommerce/internal/middleware"
)

// ─── Test Server Setup ────────────────────────────────────────────────────────

var testServer *httptest.Server

func TestMain(m *testing.M) {
	// In-memory SQLite for tests — fresh DB every run
	db, err := database.Init("file::memory:?cache=shared&_foreign_keys=on")
	if err != nil {
		panic("failed to init test db: " + err.Error())
	}
	defer db.Close()

	h := handlers.New(db)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/users", h.UsersHandler)
	mux.HandleFunc("/api/users/", h.UserHandler)
	mux.HandleFunc("/api/products", h.ProductsHandler)
	mux.HandleFunc("/api/products/", h.ProductHandler)
	mux.HandleFunc("/api/orders", h.OrdersHandler)
	mux.HandleFunc("/api/orders/", h.OrderHandler)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	testServer = httptest.NewServer(middleware.Recovery(middleware.Logger(mux)))
	defer testServer.Close()

	os.Exit(m.Run())
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func doRequest(t *testing.T, method, path string, body interface{}) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		b, _ := json.Marshal(body)
		buf = *bytes.NewBuffer(b)
	}
	req, err := http.NewRequest(method, testServer.URL+path, &buf)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	return resp
}

func decodeBody(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func decodeList(t *testing.T, resp *http.Response) []interface{} {
	t.Helper()
	defer resp.Body.Close()
	var result []interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

func assertStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Errorf("expected status %d, got %d", want, resp.StatusCode)
		resp.Body.Close()
	}
}

func idPath(base string, id float64) string {
	return fmt.Sprintf("%s/%.0f", base, id)
}

func createUser(t *testing.T, name, email, password string) map[string]interface{} {
	t.Helper()
	resp := doRequest(t, "POST", "/api/users", map[string]interface{}{
		"name": name, "email": email, "password": password,
	})
	assertStatus(t, resp, http.StatusCreated)
	return decodeBody(t, resp)
}

func createProduct(t *testing.T, name string, price float64, stock int) map[string]interface{} {
	t.Helper()
	resp := doRequest(t, "POST", "/api/products", map[string]interface{}{
		"name": name, "price": price, "stock": stock,
	})
	assertStatus(t, resp, http.StatusCreated)
	return decodeBody(t, resp)
}

// ─── Health ───────────────────────────────────────────────────────────────────

func TestHealth(t *testing.T) {
	resp := doRequest(t, "GET", "/api/health", nil)
	assertStatus(t, resp, http.StatusOK)
	body := decodeBody(t, resp)
	if body["status"] != "ok" {
		t.Errorf("expected status=ok, got %v", body["status"])
	}
}

// ─── Users ────────────────────────────────────────────────────────────────────

func TestCreateAndGetUser(t *testing.T) {
	user := createUser(t, "Alice", "alice@test.com", "secret")
	if user["name"] != "Alice" {
		t.Errorf("expected name Alice, got %v", user["name"])
	}
	id := user["id"].(float64)
	resp := doRequest(t, "GET", idPath("/api/users", id), nil)
	assertStatus(t, resp, http.StatusOK)
	resp.Body.Close()
}

func TestDuplicateEmail(t *testing.T) {
	createUser(t, "Bob", "bob@test.com", "pass")
	resp := doRequest(t, "POST", "/api/users", map[string]interface{}{
		"name": "Bob2", "email": "bob@test.com", "password": "pass",
	})
	assertStatus(t, resp, http.StatusConflict)
	resp.Body.Close()
}

func TestLoginSuccess(t *testing.T) {
	createUser(t, "Carol", "carol@test.com", "pw123")
	resp := doRequest(t, "POST", "/api/users/login", map[string]interface{}{
		"email": "carol@test.com", "password": "pw123",
	})
	assertStatus(t, resp, http.StatusOK)
	body := decodeBody(t, resp)
	if body["message"] != "login successful" {
		t.Errorf("expected login successful, got %v", body["message"])
	}
}

func TestLoginWrongPassword(t *testing.T) {
	createUser(t, "Dan", "dan@test.com", "correct")
	resp := doRequest(t, "POST", "/api/users/login", map[string]interface{}{
		"email": "dan@test.com", "password": "wrong",
	})
	assertStatus(t, resp, http.StatusUnauthorized)
	resp.Body.Close()
}

func TestListUsers(t *testing.T) {
	resp := doRequest(t, "GET", "/api/users", nil)
	assertStatus(t, resp, http.StatusOK)
	list := decodeList(t, resp)
	if list == nil {
		t.Error("expected a list, got nil")
	}
}

func TestUserNotFound(t *testing.T) {
	resp := doRequest(t, "GET", "/api/users/999999", nil)
	assertStatus(t, resp, http.StatusNotFound)
	resp.Body.Close()
}

func TestDeleteUser(t *testing.T) {
	user := createUser(t, "Eve", "eve@test.com", "pw")
	id := user["id"].(float64)
	resp := doRequest(t, "DELETE", idPath("/api/users", id), nil)
	assertStatus(t, resp, http.StatusOK)
	resp.Body.Close()

	resp2 := doRequest(t, "GET", idPath("/api/users", id), nil)
	assertStatus(t, resp2, http.StatusNotFound)
	resp2.Body.Close()
}

// ─── Products ─────────────────────────────────────────────────────────────────

func TestCreateAndGetProduct(t *testing.T) {
	p := createProduct(t, "Laptop", 999.99, 10)
	if p["name"] != "Laptop" {
		t.Errorf("expected name Laptop, got %v", p["name"])
	}
	id := p["id"].(float64)
	resp := doRequest(t, "GET", idPath("/api/products", id), nil)
	assertStatus(t, resp, http.StatusOK)
	resp.Body.Close()
}

func TestListProducts(t *testing.T) {
	resp := doRequest(t, "GET", "/api/products", nil)
	assertStatus(t, resp, http.StatusOK)
	decodeList(t, resp)
}

func TestUpdateProduct(t *testing.T) {
	p := createProduct(t, "Phone", 499.99, 5)
	id := p["id"].(float64)
	resp := doRequest(t, "PUT", idPath("/api/products", id), map[string]interface{}{
		"name": "Phone Pro", "price": 599.99, "stock": 3,
	})
	assertStatus(t, resp, http.StatusOK)
	body := decodeBody(t, resp)
	if body["name"] != "Phone Pro" {
		t.Errorf("expected Phone Pro, got %v", body["name"])
	}
}

func TestDeleteProduct(t *testing.T) {
	p := createProduct(t, "Disposable", 1.0, 1)
	id := p["id"].(float64)
	resp := doRequest(t, "DELETE", idPath("/api/products", id), nil)
	assertStatus(t, resp, http.StatusOK)
	resp.Body.Close()

	resp2 := doRequest(t, "GET", idPath("/api/products", id), nil)
	assertStatus(t, resp2, http.StatusNotFound)
	resp2.Body.Close()
}

func TestProductNotFound(t *testing.T) {
	resp := doRequest(t, "GET", "/api/products/999999", nil)
	assertStatus(t, resp, http.StatusNotFound)
	resp.Body.Close()
}

// ─── Orders ───────────────────────────────────────────────────────────────────

func TestCreateAndGetOrder(t *testing.T) {
	u := createUser(t, "Frank", "frank@test.com", "pw")
	p := createProduct(t, "Widget", 25.0, 50)

	resp := doRequest(t, "POST", "/api/orders", map[string]interface{}{
		"user_id": u["id"],
		"items":   []map[string]interface{}{{"product_id": p["id"], "quantity": 2}},
	})
	assertStatus(t, resp, http.StatusOK)
	order := decodeBody(t, resp)
	if order["total"].(float64) != 50.0 {
		t.Errorf("expected total 50.0, got %v", order["total"])
	}
	items := order["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("expected 1 order item, got %d", len(items))
	}
}

func TestOrderInsufficientStock(t *testing.T) {
	u := createUser(t, "Grace", "grace@test.com", "pw")
	p := createProduct(t, "RareItem", 100.0, 1)

	resp := doRequest(t, "POST", "/api/orders", map[string]interface{}{
		"user_id": u["id"],
		"items":   []map[string]interface{}{{"product_id": p["id"], "quantity": 999}},
	})
	assertStatus(t, resp, http.StatusBadRequest)
	resp.Body.Close()
}

func TestUpdateOrderStatus(t *testing.T) {
	u := createUser(t, "Hank", "hank@test.com", "pw")
	p := createProduct(t, "Gizmo", 10.0, 20)

	orderResp := doRequest(t, "POST", "/api/orders", map[string]interface{}{
		"user_id": u["id"],
		"items":   []map[string]interface{}{{"product_id": p["id"], "quantity": 1}},
	})
	order := decodeBody(t, orderResp)
	id := order["id"].(float64)

	resp := doRequest(t, "PUT", idPath("/api/orders", id), map[string]interface{}{
		"status": "shipped",
	})
	assertStatus(t, resp, http.StatusOK)
	updated := decodeBody(t, resp)
	if updated["status"] != "shipped" {
		t.Errorf("expected status shipped, got %v", updated["status"])
	}
}

func TestListOrders(t *testing.T) {
	resp := doRequest(t, "GET", "/api/orders", nil)
	assertStatus(t, resp, http.StatusOK)
	decodeList(t, resp)
}
