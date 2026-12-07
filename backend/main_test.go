package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetState() {
	users = map[int]user{}
	seq = 1

	_, err := setupOTELsdk(context.Background())
	if err != nil {
		panic(err)
	}

	if err := initMetrics(); err != nil {
		panic(err)
	}
}

func TestCreateUser(t *testing.T) {
	resetState()

	e := newServer()

	body := `{"name": "Divyanshu"}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected %d got %d", http.StatusCreated, rec.Code)
	}

	var u user
	if err := json.Unmarshal(rec.Body.Bytes(), &u); err != nil {
		t.Fatal(err)
	}

	if u.Name != "Divyanshu" {
		t.Fatalf("expected name Divyanshu got %s", u.Name)
	}

	if u.ID != 1 {
		t.Fatalf("expected ID 1 got %d", u.ID)
	}
}

func TestGetUser(t *testing.T) {
	resetState()

	users[1] = user{
		ID:   1,
		Name: "Divyanshu",
	}

	e := newServer()
	req := httptest.NewRequest(http.MethodGet, "/users/1", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d got %d", http.StatusOK, rec.Code)
	}
}

func TestGetUserNotFound(t *testing.T) {
	resetState()

	e := newServer()

	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected %d got %d", http.StatusNotFound, rec.Code)
	}
}

func TestUpdateUser(t *testing.T) {
	resetState()

	users[1] = user{
		ID:   1,
		Name: "Old Name",
	}

	e := newServer()

	body := `{"name": "New Name"}`

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/users/1",
		bytes.NewBufferString(body),
	)
	req.Header.Set("Content-Type", "application/json")

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected %d got %d", http.StatusOK, rec.Code)
	}

	if users[1].Name != "New Name" {
		t.Fatalf("Expected updated name")
	}
}

func TestDeleteUser(t *testing.T) {
	resetState()

	users[1] = user{
		ID:   1,
		Name: "Divyanshu",
	}

	e := newServer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/users/1", nil)

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected %d got %d", http.StatusNoContent, rec.Code)
	}

	if _, exists := users[1]; exists {
		t.Fatalf("user should have been deleted.")
	}
}
