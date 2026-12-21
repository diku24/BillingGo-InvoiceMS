package main

import (
	"testing"

	"InvoiceMS/service"
)

func TestInvoiceRepositoryUpdateDraftIsAtomic(t *testing.T) {
	repository := newInvoiceRepository()
	stored := repository.create(testRepositoryInvoice())

	issued, err := repository.issue(stored.ID)
	if err != nil {
		t.Fatal(err)
	}
	if issued.Invoice.Status != service.InvoiceStatusIssued {
		t.Fatalf("issued status = %q, want %q", issued.Invoice.Status, service.InvoiceStatusIssued)
	}

	_, err = repository.updateDraft(stored.ID, testRepositoryInvoice())
	if err != errInvoiceNotDraft {
		t.Fatalf("updateDraft() error = %v, want %v", err, errInvoiceNotDraft)
	}
}

func TestInvoiceRepositoryIssueIsAtomic(t *testing.T) {
	repository := newInvoiceRepository()
	stored := repository.create(testRepositoryInvoice())

	if _, err := repository.issue(stored.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.issue(stored.ID); err != errInvoiceNotDraft {
		t.Fatalf("second issue() error = %v, want %v", err, errInvoiceNotDraft)
	}
}

func TestInvoiceRepositoryAtomicOperationsReportMissingInvoices(t *testing.T) {
	repository := newInvoiceRepository()

	if _, err := repository.updateDraft("missing", testRepositoryInvoice()); err != errInvoiceNotFound {
		t.Fatalf("updateDraft() error = %v, want %v", err, errInvoiceNotFound)
	}
	if _, err := repository.issue("missing"); err != errInvoiceNotFound {
		t.Fatalf("issue() error = %v, want %v", err, errInvoiceNotFound)
	}
}

func testRepositoryInvoice() service.Invoice {
	invoice, err := service.NewDraftInvoice("customer-1", "USD", []service.LineItem{{Quantity: 1, UnitPriceMinor: 100}})
	if err != nil {
		panic(err)
	}
	return invoice
}
