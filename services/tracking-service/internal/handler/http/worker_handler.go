package httphandler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

func (h *Handler) GetWorkersStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(
			map[string]string{"error": http.StatusText(http.StatusMethodNotAllowed)},
		)
		return
	}

	// TODO: Do middleware
	h.log.Debug("received", slog.Any("action", "request_received"))
	workers, err := h.srv.GetAllWorkers(r.Context())
	if err != nil {
		h.log.Error("get workers status failed", slog.Any("err", err))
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
	if err := json.NewEncoder(w).Encode(workers); err != nil {
		h.log.Error("encode response failed", slog.Any("err", err))
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}
