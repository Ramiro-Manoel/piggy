package refresh

import "fmt"

type service struct {
	account            accountSyncer
	card               cardSyncer
	accountTransaction syncer
	invoice            syncer
	cardTransaction    syncer
}

func NewService(account accountSyncer, card cardSyncer, accountTransaction syncer, invoice syncer, cardTransaction syncer) *service {
	return &service{
		account:            account,
		card:               card,
		accountTransaction: accountTransaction,
		invoice:            invoice,
		cardTransaction:    cardTransaction,
	}
}

func (s *service) Sync(institutionID string) error {
	if err := s.account.Sync(institutionID); err != nil {
		return fmt.Errorf("Sync: sync accounts: %w", err)
	}
	if err := s.card.Sync(institutionID); err != nil {
		return fmt.Errorf("Sync: sync cards: %w", err)
	}

	accounts, err := s.account.List()
	if err != nil {
		return fmt.Errorf("Sync: list accounts: %w", err)
	}
	for _, a := range accounts {
		if err := s.accountTransaction.Sync(a.ID); err != nil {
			return fmt.Errorf("Sync: sync account %s transactions: %w", a.ID, err)
		}
	}

	cards, err := s.card.List()
	if err != nil {
		return fmt.Errorf("Sync: list cards: %w", err)
	}
	for _, c := range cards {
		if err := s.invoice.Sync(c.ID); err != nil {
			return fmt.Errorf("Sync: sync card %s invoices: %w", c.ID, err)
		}
		if err := s.cardTransaction.Sync(c.ID); err != nil {
			return fmt.Errorf("Sync: sync card %s transactions: %w", c.ID, err)
		}
	}

	return nil
}
