package memory

import (
	"slices"

	"github.com/Ramiro-Manoel/piggy/internal/transaction"
)

type cardTransactionRepository struct {
	transactions []transaction.CardTransaction
}

func NewCardTransactionRepository() *cardTransactionRepository {
	return &cardTransactionRepository{transactions: make([]transaction.CardTransaction, 0)}
}

func (r *cardTransactionRepository) Save(t transaction.CardTransaction) error {
	for i := range r.transactions {
		if r.transactions[i].Ref == t.Ref {
			t.ID = r.transactions[i].ID
			t.CategoryID = r.transactions[i].CategoryID
			r.transactions[i] = t
			return nil
		}
	}
	r.transactions = append(r.transactions, t)
	return nil
}

func (r *cardTransactionRepository) Read(id string) (transaction.CardTransaction, error) {
	for i := range r.transactions {
		if r.transactions[i].ID == id {
			return r.transactions[i], nil
		}
	}
	return transaction.CardTransaction{}, transaction.ErrNotFound
}

func (r *cardTransactionRepository) List(f transaction.CardFilter) ([]transaction.CardTransaction, error) {
	transactions := []transaction.CardTransaction{}
	for _, t := range r.transactions {
		if len(f.InvoiceIDs) > 0 && !slices.Contains(f.InvoiceIDs, t.InvoiceID) {
			continue
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}
