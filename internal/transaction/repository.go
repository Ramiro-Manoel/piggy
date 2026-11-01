package transaction

import "errors"

var ErrNotFound = errors.New("transaction not found")

type accountRepository interface {
	Save(AccountTransaction) error
	Read(id string) (AccountTransaction, error)
	List(AccountFilter) ([]AccountTransaction, error)
}

type cardRepository interface {
	Save(CardTransaction) error
	Read(id string) (CardTransaction, error)
	List(CardFilter) ([]CardTransaction, error)
}
