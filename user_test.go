package main

import (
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
