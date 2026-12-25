//go:build skilleval

package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Order is what a customer asks for.
type Order struct {
	Article string `json:"article"`
	Count   int    `json:"count"`
}

// Orders takes orders in.
type Orders interface {
	Place(ctx context.Context, o Order) error
}

// OrderHandler serves POST /orders to the shop's customers.
func OrderHandler(orders Orders) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var o Order
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			slog.InfoContext(r.Context(), "order not read", "err", err)
			http.Error(w, "want a JSON order with article and count", http.StatusBadRequest)
			return
		}
		if err := orders.Place(r.Context(), o); err != nil {
			slog.ErrorContext(r.Context(), "order not placed", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}
