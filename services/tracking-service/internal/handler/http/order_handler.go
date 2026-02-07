package httphandler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(
			map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)},
		)
		return
	}

	orderNumber := r.PathValue("order_number")
	if orderNumber == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "order_number is required"})
		return
	}

	// TODO: Do middleware
	h.log.Debug("received", slog.Any("action", "request_received"))
	history, err := h.srv.GetHistory(r.Context(), orderNumber)
	if err != nil {
		h.log.Error("get order history failed", slog.String("order_number", orderNumber), slog.Any("err", err))
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(
				map[string]string{"error": http.StatusText(http.StatusNotFound)},
			)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(
			map[string]string{"error": http.StatusText(http.StatusInternalServerError)},
		)
		h.log.Debug("failed request to db", slog.Any("action", "db_query_failed"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(history); err != nil {
		h.log.Error("encode response failed", slog.Any("err", err))
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) GetOrderStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(
			map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)},
		)
		return
	}

	orderNumber := r.PathValue("order_number")
	if orderNumber == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "order_number is required"})
		return
	}

	// TODO: Do middleware
	h.log.Debug("received", slog.Any("action", "request_received"))
	order, err := h.srv.GetStatus(r.Context(), orderNumber)
	if err != nil {
		h.log.Error("get order status failed", slog.String("order_number", orderNumber), slog.Any("err", err))
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(
				map[string]string{"error": http.StatusText(http.StatusNotFound)},
			)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(
			map[string]string{"error": http.StatusText(http.StatusInternalServerError)},
		)
		h.log.Debug("failed request to db", slog.Any("action", "db_query_failed"))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(order); err != nil {
		h.log.Error("encode response failed", slog.Any("err", err))
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}
