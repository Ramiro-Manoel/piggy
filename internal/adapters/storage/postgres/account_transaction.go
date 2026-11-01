package postgres

import (
	"context"
	"errors"

	"github.com/Ramiro-Manoel/piggy/internal/transaction"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func toAccountTransaction(row accountTransactionRow) transaction.AccountTransaction {
	t := transaction.AccountTransaction{AccountID: row.AccountID}
	t.ID = row.ID
	t.Ref.ExternalID = row.ExternalID
	t.Ref.Source = row.Source
	t.Description = row.Description
	t.Amount = row.Amount
	t.Date = row.Date
	t.CategoryID = row.CategoryID

	return t
}

type accountTransactionRepository struct {
	db *pgxpool.Pool
}

func NewAccountTransactionRepository(db *pgxpool.Pool) *accountTransactionRepository {
	return &accountTransactionRepository{db: db}
}

func (r *accountTransactionRepository) Save(t transaction.AccountTransaction) error {
	_, err := r.db.Exec(context.Background(), `
		INSERT INTO account_transactions (id, external_id, source, description, amount, date, category_id, account_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (external_id, source) WHERE external_id IS NOT NULL DO UPDATE SET
				description = EXCLUDED.description,
				amount      = EXCLUDED.amount,
				date        = EXCLUDED.date
		`, t.ID, t.Ref.ExternalID, t.Ref.Source, t.Description, t.Amount, t.Date, t.CategoryID, t.AccountID)

	return err
}

func (r *accountTransactionRepository) Read(id string) (transaction.AccountTransaction, error) {
	rows, err := r.db.Query(context.Background(), `
	SELECT * FROM account_transactions WHERE id = $1
	`, id)
	if err != nil {
		return transaction.AccountTransaction{}, err
	}
	defer rows.Close()

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[accountTransactionRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return transaction.AccountTransaction{}, transaction.ErrNotFound
	}
	if err != nil {
		return transaction.AccountTransaction{}, err
	}

	return toAccountTransaction(row), nil
}
func (r *accountTransactionRepository) List(f transaction.AccountFilter) ([]transaction.AccountTransaction, error) {
	var accountIDs []string
	if len(f.AccountIDs) > 0 {
		accountIDs = f.AccountIDs
	}

	rows, err := r.db.Query(context.Background(), `
	SELECT * FROM account_transactions
	WHERE ($1::text[] IS NULL OR account_id = ANY($1))
	ORDER BY date
	`, accountIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactionRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[accountTransactionRow])
	if err != nil {
		return nil, err
	}

	transactions := make([]transaction.AccountTransaction, 0, len(transactionRows))
	for _, row := range transactionRows {
		transactions = append(transactions, toAccountTransaction(row))
	}
	return transactions, nil
}
