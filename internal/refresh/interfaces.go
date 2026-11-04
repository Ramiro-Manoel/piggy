package refresh

import (
	"github.com/Ramiro-Manoel/piggy/internal/account"
	"github.com/Ramiro-Manoel/piggy/internal/card"
)

type accountSyncer interface {
	List() ([]account.Account, error)
	Sync(institutionID string) error
}

type cardSyncer interface {
	List() ([]card.Card, error)
	Sync(institutionID string) error
}

type syncer interface {
	Sync(id string) error
}
