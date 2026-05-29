package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Status string

const (
	StatusPending    Status = "Pending"
	StatusInProgress Status = "In Progress"
	StatusCompleted  Status = "Completed"
)

type Order struct {
	ID           int    `json:"id"`
	ClientName   string `json:"clientName"`
	ProjectType  string `json:"projectType"`
	Status       Status `json:"status"`
	DeliveryDate string `json:"deliveryDate"`
}

type OrderStore struct {
	mu     sync.RWMutex
	nextID int
	orders map[int]Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{nextID: 1, orders: make(map[int]Order)}
}

func (s *OrderStore) Create(o Order) Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	o.ID = s.nextID
	s.nextID++
	s.orders[o.ID] = o
	return o
}

func (s *OrderStore) Get(id int) (Order, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.orders[id]
	return o, ok
}

func (s *OrderStore) Update(id int, o Order) (Order, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orders[id]; !ok {
		return Order{}, false
	}
	o.ID = id
	s.orders[id] = o
	return o, true
}

func (s *OrderStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.orders[id]; !ok {
		return false
	}
	delete(s.orders, id)
	return true
}

func (s *OrderStore) List(status string) []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		if status == "" || string(o.Status) == status {
			out = append(out, o)
		}
	}
	return out
}

type App struct {
	store  *OrderStore
	apiKey string
}

func NewApp(apiKey string) *App {
	return &App{store: NewOrderStore(), apiKey: apiKey}
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.health)
	mux.HandleFunc("/orders", a.withAPIKey(a.ordersHandler))
	mux.HandleFunc("/orders/", a.withAPIKey(a.orderByIDHandler))
	return mux
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) withAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.apiKey == "" {
			next(w, r)
			return
		}
		if r.Header.Get("X-API-Key") != a.apiKey {
			writeError(w, http.StatusUnauthorized, "missing or invalid API key")
			return
		}
		next(w, r)
	}
}

func (a *App) ordersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var o Order
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := validateOrder(o); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		created := a.store.Create(o)
		writeJSON(w, http.StatusCreated, created)
	case http.MethodGet:
		status := r.URL.Query().Get("status")
		if status != "" && !isValidStatus(Status(status)) {
			writeError(w, http.StatusBadRequest, "status must be Pending, In Progress, or Completed")
			return
		}
		writeJSON(w, http.StatusOK, a.store.List(status))
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (a *App) orderByIDHandler(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.URL.Path)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	switch r.Method {
	case http.MethodGet:
		o, ok := a.store.Get(id)
		if !ok {
			writeError(w, http.StatusNotFound, "order not found")
			return
		}
		writeJSON(w, http.StatusOK, o)
	case http.MethodPut:
		var o Order
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}
		if err := validateOrder(o); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		updated, ok := a.store.Update(id, o)
		if !ok {
			writeError(w, http.StatusNotFound, "order not found")
			return
		}
		writeJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		if !a.store.Delete(id) {
			writeError(w, http.StatusNotFound, "order not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func parseID(path string) (int, error) {
	idPart := strings.TrimPrefix(path, "/orders/")
	if idPart == "" || strings.Contains(idPart, "/") {
		return 0, errors.New("invalid order id")
	}
	id, err := strconv.Atoi(idPart)
	if err != nil || id <= 0 {
		return 0, errors.New("order id must be a positive integer")
	}
	return id, nil
}

func validateOrder(o Order) error {
	if strings.TrimSpace(o.ClientName) == "" {
		return errors.New("clientName is required")
	}
	if strings.TrimSpace(o.ProjectType) == "" {
		return errors.New("projectType is required")
	}
	if !isValidStatus(o.Status) {
		return errors.New("status must be Pending, In Progress, or Completed")
	}
	if _, err := time.Parse("2006-01-02", o.DeliveryDate); err != nil {
		return errors.New("deliveryDate must be in YYYY-MM-DD format")
	}
	return nil
}

func isValidStatus(s Status) bool {
	return s == StatusPending || s == StatusInProgress || s == StatusCompleted
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func main() {
	app := NewApp("dev-secret")
	log.Println("orders API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", app.routes()))
}
