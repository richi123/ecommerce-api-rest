import pytest
import requests

BASE_URL = "http://localhost:8080/api"


@pytest.fixture(autouse=True)
def setup_data():
    """Clean slate: tests should be run on a fresh server or handle conflicts."""
    yield


# ─── Health ──────────────────────────────────────────────────

def test_health():
    r = requests.get(f"{BASE_URL}/health")
    assert r.status_code == 200
    assert r.json()["status"] == "ok"


# ─── Users ───────────────────────────────────────────────────

def test_create_and_get_user():
    payload = {"name": "Alice", "email": "alice@example.com", "password": "secret"}
    r = requests.post(f"{BASE_URL}/users", json=payload)
    assert r.status_code == 201
    user = r.json()
    assert user["name"] == "Alice"
    assert user["email"] == "alice@example.com"
    assert "id" in user

    # GET user by ID
    uid = user["id"]
    r2 = requests.get(f"{BASE_URL}/users/{uid}")
    assert r2.status_code == 200
    assert r2.json()["id"] == uid


def test_duplicate_email():
    payload = {"name": "Bob", "email": "bob@example.com", "password": "pass"}
    requests.post(f"{BASE_URL}/users", json=payload)
    r = requests.post(f"{BASE_URL}/users", json=payload)
    assert r.status_code == 409  # Conflict


def test_login_success():
    requests.post(f"{BASE_URL}/users", json={"name": "Carol", "email": "carol@example.com", "password": "pw123"})
    r = requests.post(f"{BASE_URL}/users/login", json={"email": "carol@example.com", "password": "pw123"})
    assert r.status_code == 200
    assert r.json()["message"] == "login successful"


def test_login_wrong_password():
    r = requests.post(f"{BASE_URL}/users/login", json={"email": "carol@example.com", "password": "wrong"})
    assert r.status_code == 401


def test_list_users():
    r = requests.get(f"{BASE_URL}/users")
    assert r.status_code == 200
    assert isinstance(r.json(), list)


def test_user_not_found():
    r = requests.get(f"{BASE_URL}/users/999999")
    assert r.status_code == 404


# ─── Products ────────────────────────────────────────────────

def test_create_and_get_product():
    payload = {"name": "Laptop", "description": "A great laptop", "price": 999.99, "stock": 10}
    r = requests.post(f"{BASE_URL}/products", json=payload)
    assert r.status_code == 201
    p = r.json()
    assert p["name"] == "Laptop"
    assert p["price"] == 999.99

    pid = p["id"]
    r2 = requests.get(f"{BASE_URL}/products/{pid}")
    assert r2.status_code == 200
    assert r2.json()["id"] == pid


def test_list_products():
    r = requests.get(f"{BASE_URL}/products")
    assert r.status_code == 200
    assert isinstance(r.json(), list)


def test_update_product():
    r = requests.post(f"{BASE_URL}/products", json={"name": "Phone", "price": 499.99, "stock": 5})
    pid = r.json()["id"]
    r2 = requests.put(f"{BASE_URL}/products/{pid}", json={"name": "Phone Pro", "price": 599.99, "stock": 3})
    assert r2.status_code == 200
    assert r2.json()["name"] == "Phone Pro"


def test_delete_product():
    r = requests.post(f"{BASE_URL}/products", json={"name": "ToDelete", "price": 1.0, "stock": 1})
    pid = r.json()["id"]
    r2 = requests.delete(f"{BASE_URL}/products/{pid}")
    assert r2.status_code == 200
    r3 = requests.get(f"{BASE_URL}/products/{pid}")
    assert r3.status_code == 404


def test_product_not_found():
    r = requests.get(f"{BASE_URL}/products/999999")
    assert r.status_code == 404


# ─── Orders ──────────────────────────────────────────────────

def test_create_and_get_order():
    # Need a user and product
    u = requests.post(f"{BASE_URL}/users", json={"name": "Dave", "email": "dave@example.com", "password": "pw"}).json()
    p = requests.post(f"{BASE_URL}/products", json={"name": "Widget", "price": 25.0, "stock": 50}).json()

    payload = {"user_id": u["id"], "items": [{"product_id": p["id"], "quantity": 2}]}
    r = requests.post(f"{BASE_URL}/orders", json=payload)
    assert r.status_code == 200
    order = r.json()
    assert order["total"] == 50.0
    assert len(order["items"]) == 1

    oid = order["id"]
    r2 = requests.get(f"{BASE_URL}/orders/{oid}")
    assert r2.status_code == 200
    assert r2.json()["id"] == oid


def test_order_insufficient_stock():
    u = requests.post(f"{BASE_URL}/users", json={"name": "Eve", "email": "eve@example.com", "password": "pw"}).json()
    p = requests.post(f"{BASE_URL}/products", json={"name": "Rare Item", "price": 100.0, "stock": 1}).json()

    payload = {"user_id": u["id"], "items": [{"product_id": p["id"], "quantity": 999}]}
    r = requests.post(f"{BASE_URL}/orders", json=payload)
    assert r.status_code == 400


def test_update_order_status():
    u = requests.post(f"{BASE_URL}/users", json={"name": "Frank", "email": "frank@example.com", "password": "pw"}).json()
    p = requests.post(f"{BASE_URL}/products", json={"name": "Gizmo", "price": 10.0, "stock": 20}).json()
    o = requests.post(f"{BASE_URL}/orders", json={"user_id": u["id"], "items": [{"product_id": p["id"], "quantity": 1}]}).json()

    r = requests.put(f"{BASE_URL}/orders/{o['id']}", json={"status": "shipped"})
    assert r.status_code == 200
    assert r.json()["status"] == "shipped"


def test_list_orders():
    r = requests.get(f"{BASE_URL}/orders")
    assert r.status_code == 200
    assert isinstance(r.json(), list)
