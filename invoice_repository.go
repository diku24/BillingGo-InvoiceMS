package main

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"InvoiceMS/service"
)

var (
	errInvoiceNotFound = errors.New("invoice not found")
	errInvoiceNotDraft = errors.New("invoice is not a draft")
)

type storedInvoice struct {
	ID      string
	Invoice service.Invoice
}

type invoiceRepository struct {
	mu       sync.RWMutex
	nextID   uint64
	invoices map[string]storedInvoice
}

func newInvoiceRepository() *invoiceRepository {
	return &invoiceRepository{invoices: make(map[string]storedInvoice)}
}

func (repository *invoiceRepository) create(invoice service.Invoice) storedInvoice {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	repository.nextID++
	id := fmt.Sprintf("inv-%d", repository.nextID)
	stored := storedInvoice{ID: id, Invoice: cloneInvoice(invoice)}
	repository.invoices[id] = stored
	return cloneStoredInvoice(stored)
}

func (repository *invoiceRepository) get(id string) (storedInvoice, bool) {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	stored, ok := repository.invoices[id]
	if !ok {
		return storedInvoice{}, false
	}
	return cloneStoredInvoice(stored), true
}

func (repository *invoiceRepository) list() []storedInvoice {
	repository.mu.RLock()
	defer repository.mu.RUnlock()

	invoices := make([]storedInvoice, 0, len(repository.invoices))
	for _, stored := range repository.invoices {
		invoices = append(invoices, cloneStoredInvoice(stored))
	}
	sort.Slice(invoices, func(left, right int) bool {
		return invoices[left].ID < invoices[right].ID
	})
	return invoices
}

func (repository *invoiceRepository) update(id string, invoice service.Invoice) (storedInvoice, bool) {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	if _, ok := repository.invoices[id]; !ok {
		return storedInvoice{}, false
	}
	stored := storedInvoice{ID: id, Invoice: cloneInvoice(invoice)}
	repository.invoices[id] = stored
	return cloneStoredInvoice(stored), true
}

func (repository *invoiceRepository) updateDraft(id string, invoice service.Invoice) (storedInvoice, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	stored, ok := repository.invoices[id]
	if !ok {
		return storedInvoice{}, errInvoiceNotFound
	}
	if stored.Invoice.Status != service.InvoiceStatusDraft {
		return storedInvoice{}, errInvoiceNotDraft
	}

	updated := storedInvoice{ID: id, Invoice: cloneInvoice(invoice)}
	repository.invoices[id] = updated
	return cloneStoredInvoice(updated), nil
}

func (repository *invoiceRepository) issue(id string) (storedInvoice, error) {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	stored, ok := repository.invoices[id]
	if !ok {
		return storedInvoice{}, errInvoiceNotFound
	}
	issued, err := service.IssueInvoice(stored.Invoice)
	if err != nil {
		return storedInvoice{}, errInvoiceNotDraft
	}

	updated := storedInvoice{ID: id, Invoice: cloneInvoice(issued)}
	repository.invoices[id] = updated
	return cloneStoredInvoice(updated), nil
}

func (repository *invoiceRepository) delete(id string) bool {
	repository.mu.Lock()
	defer repository.mu.Unlock()

	if _, ok := repository.invoices[id]; !ok {
		return false
	}
	delete(repository.invoices, id)
	return true
}

func cloneStoredInvoice(stored storedInvoice) storedInvoice {
	stored.Invoice = cloneInvoice(stored.Invoice)
	return stored
}

func cloneInvoice(invoice service.Invoice) service.Invoice {
	invoice.Items = append([]service.LineItem(nil), invoice.Items...)
	return invoice
}
