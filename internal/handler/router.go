package handler

import (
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
