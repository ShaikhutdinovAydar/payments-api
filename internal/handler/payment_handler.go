package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"payments-api/internal/model"
	"payments-api/internal/service"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type PaymentHandler struct {
	service service.PaymentService
	logger  *zap.SugaredLogger
}

func NewPaymentHandler(s service.PaymentService, logger *zap.SugaredLogger) *PaymentHandler {
	return &PaymentHandler{
		service: s,
		logger:  logger,
	}
}

func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {
	var p model.Payment
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		h.logger.Warnw("failed to decode request body", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.logger.Infow("creating payment", "user_id", p.UserID, "amount", p.Amount)

	err = h.service.CreatePayment(&p)
	if err != nil {
		h.logger.Errorw("failed to create payment", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Infow("payment created successfully", "payment_id", p.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *PaymentHandler) GetAllPayments(w http.ResponseWriter, r *http.Request) {
	h.logger.Infow("fetching all payments")

	payments, err := h.service.ListPayments()
	if err != nil {
		h.logger.Errorw("failed to fetch payments", "error", err)
		http.Error(w, "Failed to fetch payments: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}

func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warnw("invalid payment id", "id", idStr, "error", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	h.logger.Infow("fetching payment by id", "payment_id", id)

	payment, err := h.service.GetPayment(id)
	if err != nil {
		h.logger.Errorw("payment not found", "payment_id", id, "error", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payment)
}

func (h *PaymentHandler) UpdatePayment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warnw("invalid payment id for update", "id", idStr, "error", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var p model.Payment
	err = json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		h.logger.Warnw("failed to decode request body for update", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	p.ID = id
	h.logger.Infow("updating payment", "payment_id", id)

	err = h.service.UpdatePayment(&p)
	if err != nil {
		if err.Error() == "payment not found" {
			h.logger.Warnw("payment not found for update", "payment_id", id)
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		h.logger.Errorw("failed to update payment", "payment_id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Infow("payment updated successfully", "payment_id", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// Удаление платежа
func (h *PaymentHandler) DeletePayment(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warnw("invalid payment id for delete", "id", idStr, "error", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	h.logger.Infow("deleting payment", "payment_id", id)

	err = h.service.DeletePayment(id)
	if err != nil {
		if err.Error() == "payment not found" {
			h.logger.Warnw("payment not found for delete", "payment_id", id)
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		h.logger.Errorw("failed to delete payment", "payment_id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Infow("payment deleted successfully", "payment_id", id)

	w.WriteHeader(http.StatusNoContent)
}

func (h *PaymentHandler) GetPaymentInCurrency(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	currency := r.URL.Query().Get("currency")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Warnw("invalid payment id for converted", "id", idStr, "error", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if currency == "" {
		h.logger.Warnw("invalid payment currency for converted", "id", idStr, "error", err)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	h.logger.Infow("payment converting...", "payment_id", id)

	payment, converted, err := h.service.GetPaymentInCurrency(id, currency)
	if err != nil {
		h.logger.Warn("invalid to connect in service", "id", idStr, "error", err)
		http.Error(w, err.Error(), 500)
		return
	}

	resp := map[string]interface{}{
		"id":               payment.ID,
		"user_id":          payment.UserID,
		"original_amount":  payment.Amount,
		"converted_amount": converted,
		"target_currency":  currency,
	}

	json.NewEncoder(w).Encode(resp)

}
