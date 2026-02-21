package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserStoreCreate(t *testing.T) {
	store := NewUserStore()
	user := store.Create("Alice", "alice@example.com")

	if user.ID != 1 {
		t.Errorf("expected ID 1, got %d", user.ID)
	}
	if user.Name != "Alice" {
		t.Errorf("expected name Alice, got %s", user.Name)
	}
}

func TestUserStoreGet(t *testing.T) {
	store := NewUserStore()
	created := store.Create("Bob", "bob@example.com")

	got := store.Get(created.ID)
	if got == nil {
		t.Fatal("expected user, got nil")
	}
	if got.Email != "bob@example.com" {
		t.Errorf("expected bob@example.com, got %s", got.Email)
	}

	missing := store.Get(999)
	if missing != nil {
		t.Error("expected nil for missing user")
	}
}

func TestUserStoreDelete(t *testing.T) {
	store := NewUserStore()
	user := store.Create("Charlie", "charlie@example.com")

	if !store.Delete(user.ID) {
		t.Error("expected delete to return true")
	}
	if store.Delete(user.ID) {
		t.Error("expected second delete to return false")
	}
	if store.Get(user.ID) != nil {
		t.Error("expected nil after delete")
	}
}

func TestUserStoreList(t *testing.T) {
	store := NewUserStore()
	store.Create("A", "a@test.com")
	store.Create("B", "b@test.com")

	users := store.List()
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %d", len(users))
	}
}

func TestRegisterUserHandlersCreateAndGet(t *testing.T) {
	store := NewUserStore()
	mux := http.NewServeMux()
	registerUserHandlers(mux, store)

	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"name":"Alice","email":"alice@example.com"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	var created User
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID != 1 {
		t.Errorf("expected user id 1, got %d", created.ID)
	}
	if created.Name != "Alice" {
		t.Errorf("expected Alice, got %s", created.Name)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%d", created.ID), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var got User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if got.ID != created.ID || got.Name != created.Name || got.Email != created.Email {
		t.Fatalf("mismatch user payload: %+v", got)
	}
}

func TestRegisterUserHandlersListAndDelete(t *testing.T) {
	store := NewUserStore()
	store.Create("A", "a@example.com")
	store.Create("B", "b@example.com")

	mux := http.NewServeMux()
	registerUserHandlers(mux, store)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var users []User
	if err := json.NewDecoder(rec.Body).Decode(&users); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/users/1", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/1", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", rec.Code)
	}
}

func TestRegisterUserHandlersErrors(t *testing.T) {
	store := NewUserStore()
	mux := http.NewServeMux()
	registerUserHandlers(mux, store)

	tests := []struct {
		name string
		req  *http.Request
		code int
	}{
		{
			name: "invalid json",
			req:  httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`not-json`)),
			code: http.StatusBadRequest,
		},
		{
			name: "invalid user id",
			req:  httptest.NewRequest(http.MethodGet, "/users/abc", nil),
			code: http.StatusBadRequest,
		},
		{
			name: "method not allowed",
			req:  httptest.NewRequest(http.MethodPut, "/users", nil),
			code: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, tt.req)
			if rec.Code != tt.code {
				t.Fatalf("expected %d, got %d", tt.code, rec.Code)
			}
		})
	}
}
