package httphandler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"unicode/utf8"
)

type Handler struct {
	log *slog.Logger
	// srv service
}

type RequestOrder struct {
	CustomerName    string `json:"customer_name"`
	OrderType       string `json:"order_type"`
	DeliveryAddress string `json:"delivery_address,omitempty"`
	TableNumber     int    `json:"table_number,omitempty"`

	Items []Items `json:"items"`
}

type Items struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float32 `json:"price"`
}

const (
	takeout  = "takeout"
	delivery = "delivery"
	dine_in  = "dine_in"
)

var order_type map[string]bool = map[string]bool{
	takeout:  true,
	delivery: true,
	dine_in:  true,
}

var customerNameRegex = regexp.MustCompile("^[A-Za-z]+([ '-][A-Za-z]+)*$")

func (h *Handler) validateCustomerName(name string) bool {
	return customerNameRegex.MatchString(name)
}

func New(log *slog.Logger) Handler {
	return Handler{
		log: log,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/orders", h.OrderHandler)

	return mux
}

func (h *Handler) OrderHandler(w http.ResponseWriter, r *http.Request) {
	var req RequestOrder

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if !h.ValidateRequest(req) {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if err := json.NewEncoder(w).Encode(req); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ValidateRequest(req RequestOrder) bool {
	if !h.validateCustomerName(req.CustomerName) {
		return false
	}

	if utf8.RuneCountInString(req.CustomerName) < 1 || utf8.RuneCountInString(req.CustomerName) > 100 {
		return false
	}

	if !order_type[req.OrderType] {
		return false
	}

	if len(req.Items) < 1 || len(req.Items) > 20 {
		return false
	}

	switch req.OrderType {
	case takeout:
		if req.DeliveryAddress != "" || req.TableNumber != 0 {
			return false
		}
	case delivery:
		if req.TableNumber != 0 {
			return false
		}
		if utf8.RuneCountInString(req.DeliveryAddress) < 10 {
			return false
		}
	case dine_in:
		if req.DeliveryAddress != "" {
			return false
		}
		if req.TableNumber < 1 || req.TableNumber > 100 {
			return false
		}
	}

	for _, item := range req.Items {
		if utf8.RuneCountInString(item.Name) < 1 || utf8.RuneCountInString(item.Name) > 50 {
			return false
		}
		if item.Quantity < 1 || item.Quantity > 10 {
			return false
		}
		if item.Price < 0.01 || item.Price > 999.99 {
			return false
		}
	}

	return true
}
