package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateOrder(t *testing.T) {
	app := NewApp("test-key")
	body := []byte(`{"clientName":"Acme Corp","projectType":"Control Room","status":"Pending","deliveryDate":"2026-06-30"}`)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key")
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	var created Order
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("expected JSON response: %v", err)
	}
	if created.ID != 1 || created.ClientName != "Acme Corp" || created.Status != StatusPending {
		t.Fatalf("unexpected order: %+v", created)
	}
}

func TestCreateOrderValidation(t *testing.T) {
	app := NewApp("test-key")
	body := []byte(`{"clientName":"","projectType":"Control Room","status":"Pending","deliveryDate":"2026-06-30"}`)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	req.Header.Set("X-API-Key", "test-key")
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUnauthorized(t *testing.T) {
	app := NewApp("test-key")
	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	rr := httptest.NewRecorder()

	app.routes().ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rr.Code)
	}
}
