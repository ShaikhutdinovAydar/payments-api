package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func NewRouter(h *PaymentHandler) *chi.Mux {

	r := chi.NewRouter()

	r.Post("/payments", h.CreatePayment)
	r.Get("/payments/{id}/inCurrency", h.GetPaymentInCurrency)
	r.Get("/payments/{id}", h.GetPayment)
	r.Get("/payments", h.GetAllPayments)

	r.Put("/payments/{id}", h.UpdatePayment)
	r.Delete("/payments/{id}", h.DeletePayment)

	return r
}

func (h *PaymentHandler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		h.logger.Errorw("failed to encode response", "error", err)
	}
}
