package httphandler

import (
	"encoding/json"
	"fmt"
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
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)})
		return
	}

	var req RequestOrder

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	valid, errMesssage := h.ValidateRequest(req)
	if !valid {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": errMesssage})
		return
	}

	if err := json.NewEncoder(w).Encode(req); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) ValidateRequest(req RequestOrder) (bool, string) {
	if !h.validateCustomerName(req.CustomerName) {
		return false, "customer's name must not contain special characters other than spaces, hyphens, and apostrophes."
	}

	if utf8.RuneCountInString(req.CustomerName) < 1 || utf8.RuneCountInString(req.CustomerName) > 100 {
		return false, "customer's name must contain between 1 and 100 characters"
	}

	if !order_type[req.OrderType] {
		return false, "order type must be one of: 'dine_in', 'takeout', or 'delivery'"
	}

	if len(req.Items) < 1 || len(req.Items) > 20 {
		return false, "must contain between 1 and 20 items"
	}

	switch req.OrderType {
	case takeout:
		if req.DeliveryAddress != "" || req.TableNumber != 0 {
			return false, "must not be present delivery_address and table_number"
		}
	case delivery:
		if req.TableNumber != 0 {
			return false, "must not be present table_number"
		}
		if utf8.RuneCountInString(req.DeliveryAddress) < 10 {
			return false, "delivery address must contain min 10 characters"
		}
	case dine_in:
		if req.DeliveryAddress != "" {
			return false, "must not be present delivery_address"
		}
		if req.TableNumber < 1 || req.TableNumber > 100 {
			return false, "table_number must be between 1 and 100"
		}
	}

	for _, item := range req.Items {
		if utf8.RuneCountInString(item.Name) < 1 || utf8.RuneCountInString(item.Name) > 50 {
			return false, fmt.Sprintf("item name %s: must contain between 1-50 characters", item.Name)
		}
		if item.Quantity < 1 || item.Quantity > 10 {
			return false, fmt.Sprintf("item quantity %s: must be between 1 and 10", item.Name)
		}
		if item.Price < 0.01 || item.Price > 999.99 {
			return false, fmt.Sprintf("item price %s: must be between 0.01 and 999.99", item.Name)
		}
	}

	return true, ""
}
