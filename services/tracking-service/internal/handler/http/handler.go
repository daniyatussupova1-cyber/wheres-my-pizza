package httphandler

import (
	"log/slog"
	"net/http"

	"tracking-service/internal/usecase"
)

type Handler struct {
	log *slog.Logger
	srv usecase.Service
}

func New(log *slog.Logger, srv usecase.Service) *Handler {
	return &Handler{
		log: log,
		srv: srv,
	}
}

func (h *Handler) Router() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/orders/{order_number}/status", h.GetOrderStatus)
	mux.HandleFunc("/orders/{order_number}/history", h.GetOrderHistory)
	mux.HandleFunc("/workers/status", h.GetWorkersStatus)

	return mux
}
