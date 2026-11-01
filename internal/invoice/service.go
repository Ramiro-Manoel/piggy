package invoice

import (
	"errors"
	"fmt"
	"time"

	"github.com/Ramiro-Manoel/piggy/internal/card"
	"github.com/google/uuid"
)

type service struct {
	repo     repository
	provider financeProvider
	card     cardReader
}

func NewService(r repository, p financeProvider, c cardReader) *service {
	return &service{
		repo:     r,
		provider: p,
		card:     c,
	}
}

func (s service) List(f Filter) ([]Invoice, error) {
	return s.repo.List(f)
}

func (s service) FindOrCreate(c card.Card, month time.Time) (Invoice, error) {
	inv, err := s.findInvoiceInMonth(c.ID, month)
	if err == nil {
		return inv, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Invoice{}, fmt.Errorf("FindOrCreate: %w", err)
	}

	inv, err = newInvoiceForMonth(c, month)
	if err != nil {
		return Invoice{}, fmt.Errorf("FindOrCreate: %w", err)
	}
	if err := s.repo.Create(inv); err != nil {
		return Invoice{}, fmt.Errorf("FindOrCreate: %w", err)
	}
	return inv, nil
}

func (s service) findInvoiceInMonth(cardID string, month time.Time) (Invoice, error) {
	invoices, err := s.repo.List(Filter{
		CardIDs: []string{cardID},
		DueDate: monthRange(month),
	})
	if err != nil {
		return Invoice{}, err
	}
	if len(invoices) == 0 {
		return Invoice{}, ErrNotFound
	}
	return invoices[0], nil
}

func newInvoiceForMonth(c card.Card, month time.Time) (Invoice, error) {
	if c.DueDay == nil {
		return Invoice{}, fmt.Errorf("card %s has no due day", c.ID)
	}
	dueDate := time.Date(month.Year(), month.Month(), *c.DueDay, 0, 0, 0, 0, time.UTC)

	var closeDate *time.Time
	if c.ClosingDay != nil {
		d := time.Date(month.Year(), month.Month(), *c.ClosingDay, 0, 0, 0, 0, time.UTC)
		if *c.ClosingDay > *c.DueDay {
			d = d.AddDate(0, -1, 0)
		}
		closeDate = &d
	}
	return New(c.ID, closeDate, dueDate), nil
}

func (s service) Sync(cardID string) error {
	c, err := s.card.Read(cardID)
	if err != nil {
		return fmt.Errorf("Sync: read card: %w", err)
	}

	invoices, err := s.provider.FetchInvoices(c.Ref.ExternalID)
	if err != nil {
		return fmt.Errorf("Sync: fetch invoices: %w", err)
	}

	for _, invoice := range invoices {
		invoice.CardID = c.ID
		if err := s.save(invoice); err != nil {
			return fmt.Errorf("Sync: invoice %s: %w", invoice.Ref.ExternalID, err)
		}
	}
	return nil
}

func (s service) save(invoice Invoice) error {
	existingInvoice, err := s.repo.ReadByRef(invoice.Ref)
	if errors.Is(err, ErrNotFound) {
		existingInvoice, err = s.findInvoiceInMonth(invoice.CardID, invoice.DueDate)
	}
	if errors.Is(err, ErrNotFound) {
		invoice.ID = uuid.NewString()
		return s.repo.Create(invoice)
	}
	if err != nil {
		return err
	}

	invoice.ID = existingInvoice.ID
	return s.repo.Update(invoice)
}
