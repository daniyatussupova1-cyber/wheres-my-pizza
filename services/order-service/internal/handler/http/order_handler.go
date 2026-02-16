package httphandler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"order-service/internal/entity"
	"order-service/internal/usecase"
)

type Handler struct {
	log *slog.Logger
	srv usecase.OrderService
}

func New(log *slog.Logger, srv usecase.OrderService) Handler {
	return Handler{
		log: log,
		srv: srv,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/orders", h.OrderHandler)

	return mux
}

type RequestOrder struct {
	CustomerName    string `json:"customer_name"`
	OrderType       string `json:"order_type"`
	DeliveryAddress string `json:"delivery_address,omitempty"`
	TableNumber     int    `json:"table_number,omitempty"`

	Items []Item `json:"items"`
}

type Item struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type OrderResponse struct {
	OrderNumber string             `json:"order_number"`
	Status      entity.OrderStatus `json:"status"`
	TotalAmount float64            `json:"total_amount"`
}

func toOrderResponse(o entity.Order) OrderResponse {
	return OrderResponse{
		OrderNumber: o.Number,
		Status:      o.Status,
		TotalAmount: float64(o.TotalAmount) / 100.0,
	}
}

func requestToEntity(req RequestOrder) (entity.Order, error) {
	items := make([]entity.Item, 0, len(req.Items))

	for _, reqItem := range req.Items {

		price, err := priceToInt(reqItem.Price)
		if err != nil {
			return entity.Order{}, err
		}

		items = append(items, entity.Item{
			Name:     reqItem.Name,
			Quantity: reqItem.Quantity,
			Price:    price,
		})
	}

	return entity.NewOrder(
		req.CustomerName,
		entity.OrderType(req.OrderType),
		req.DeliveryAddress,
		req.TableNumber,
		items,
	), nil
}

func priceToInt(price float64) (int64, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return 0, errors.New("invalid price")
	}
	return int64(math.Round(price * 100)), nil
}

func (h *Handler) OrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)})
		return
	}

	var req RequestOrder

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	defer r.Body.Close()

	valid, errMesssage := h.ValidateRequest(req)
	if !valid {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": errMesssage})
		return
	}

	order, err := requestToEntity(req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	createdOrder, err := h.srv.CreateOrder(r.Context(), order)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	resp := toOrderResponse(createdOrder)

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
	h.log.Debug("Order received")
}
