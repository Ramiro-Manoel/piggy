package invoice

type financeProvider interface {
	FetchInvoices(string) ([]Invoice, error)
}
