package invoice

import "github.com/Ramiro-Manoel/piggy/internal/card"

type cardReader interface {
	Read(id string) (card.Card, error)
}
