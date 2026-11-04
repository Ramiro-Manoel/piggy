package handler

import (
	"encoding/json"
	"net/http"
)

type Handler struct {
	accountTransactionSvc accountTransactionService
	cardTransactionSvc    cardTransactionService
	categorySvc           categoryService
	accountSvc            accountService
	cardSvc               cardService
	invoiceSvc            invoiceService
	refreshSvc            refreshService
	institutionID         string
}

func NewHandler(
	accountTransactionSvc accountTransactionService,
	cardTransactionSvc cardTransactionService,
	categorySvc categoryService,
	accountSvc accountService,
	cardSvc cardService,
	invoiceSvc invoiceService,
	refreshSvc refreshService,
	institutionID string,
) *Handler {
	return &Handler{
		accountTransactionSvc: accountTransactionSvc,
		cardTransactionSvc:    cardTransactionSvc,
		categorySvc:           categorySvc,
		accountSvc:            accountSvc,
		cardSvc:               cardSvc,
		invoiceSvc:            invoiceSvc,
		refreshSvc:            refreshSvc,
		institutionID:         institutionID,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /sync", h.sync)

	mux.HandleFunc("GET /accounts", h.listAccounts)
	mux.HandleFunc("POST /accounts/sync", h.syncAccounts)
	mux.HandleFunc("GET /accounts/{accountID}/transactions", h.listAccountTransactions)
	mux.HandleFunc("POST /accounts/{accountID}/transactions/sync", h.syncAccountTransactions)

	mux.HandleFunc("GET /categories", h.listCategories)
	mux.HandleFunc("POST /categories", h.createCategory)

	mux.HandleFunc("GET /cards", h.listCards)
	mux.HandleFunc("POST /cards/sync", h.syncCards)
	mux.HandleFunc("POST /cards/{cardID}/transactions/sync", h.syncCardTransactions)
	mux.HandleFunc("GET /cards/{cardID}/invoices", h.listCardInvoices)
	mux.HandleFunc("POST /cards/{cardID}/invoices/sync", h.syncCardInvoices)

	mux.HandleFunc("GET /invoices/{invoiceID}/transactions", h.listInvoiceTransactions)
}

func decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return v, err
	}
	return v, nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
