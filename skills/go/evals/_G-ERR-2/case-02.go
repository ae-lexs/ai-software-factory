//go:build skilleval

package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Accounts finds an account's balance in the database.
type Accounts interface {
	Balance(ctx context.Context, id string) (int, error)
}

// BalanceHandler serves GET /balance to the public.
func BalanceHandler(a Accounts) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cents, err := a.Balance(r.Context(), r.URL.Query().Get("id"))
		if err != nil {
			slog.ErrorContext(r.Context(), "balance", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]int{"cents": cents})
	}
}
