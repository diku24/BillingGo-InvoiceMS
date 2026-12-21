package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInvoiceCRUDRoutes(t *testing.T) {
	router := NewRouter()

	createBody := []byte(`{
		"customer_id": "customer-1",
		"currency": "USD",
		"items": [
			{"quantity": 2, "unit_price_minor": 1500, "tax_rate_bps": 500}
		]
	}`)
	createRequest := httptest.NewRequest(http.MethodPost, "/invoice", bytes.NewReader(createBody))
	createRequest.Header.Set("Content-Type", "application/json")
	createResponse := httptest.NewRecorder()

	router.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /invoice status = %d, want %d; body=%s", createResponse.Code, http.StatusCreated, createResponse.Body.String())
	}

	var created invoiceResponse
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == "" {
		t.Fatal("create response has empty invoice ID")
	}
	if created.Status != "draft" {
		t.Fatalf("create response status = %q, want draft", created.Status)
	}
	if created.TotalMinor != 3150 {
		t.Fatalf("create response total = %d, want 3150", created.TotalMinor)
	}

	getRequest := httptest.NewRequest(http.MethodGet, "/invoice/"+created.ID, nil)
	getResponse := httptest.NewRecorder()
	router.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("GET /invoice/{id} status = %d, want %d", getResponse.Code, http.StatusOK)
	}

	updateBody := []byte(`{
		"customer_id": "customer-2",
		"currency": "USD",
		"items": [
			{"quantity": 1, "unit_price_minor": 2000, "tax_rate_bps": 0}
		]
	}`)
	updateRequest := httptest.NewRequest(http.MethodPut, "/invoice/"+created.ID, bytes.NewReader(updateBody))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateResponse := httptest.NewRecorder()
	router.ServeHTTP(updateResponse, updateRequest)
	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PUT /invoice/{id} status = %d, want %d; body=%s", updateResponse.Code, http.StatusOK, updateResponse.Body.String())
	}
	var updated invoiceResponse
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.CustomerID != "customer-2" || updated.TotalMinor != 2000 {
		t.Fatalf("updated response = %+v", updated)
	}

	listRequest := httptest.NewRequest(http.MethodGet, "/invoice", nil)
	listResponse := httptest.NewRecorder()
	router.ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("GET /invoice status = %d, want %d", listResponse.Code, http.StatusOK)
	}
	var listed []invoiceResponse
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("list response = %+v, want one invoice %q", listed, created.ID)
	}

	deleteRequest := httptest.NewRequest(http.MethodDelete, "/invoice/"+created.ID, nil)
	deleteResponse := httptest.NewRecorder()
	router.ServeHTTP(deleteResponse, deleteRequest)
	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /invoice/{id} status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}

	missingRequest := httptest.NewRequest(http.MethodGet, "/invoice/"+created.ID, nil)
	missingResponse := httptest.NewRecorder()
	router.ServeHTTP(missingResponse, missingRequest)
	if missingResponse.Code != http.StatusNotFound {
		t.Fatalf("GET deleted invoice status = %d, want %d", missingResponse.Code, http.StatusNotFound)
	}
}

func TestCreateInvoiceRejectsMalformedPayload(t *testing.T) {
	router := NewRouter()
	request := httptest.NewRequest(http.MethodPost, "/invoice", bytes.NewBufferString(`{"customer_id":"customer-1","currency":"USD","items":[]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST malformed invoice status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestIssueInvoiceRoute(t *testing.T) {
	router := NewRouter()
	request := httptest.NewRequest(http.MethodPost, "/invoice", bytes.NewBufferString(`{"customer_id":"customer-1","currency":"USD","items":[{"quantity":1,"unit_price_minor":100}]}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create invoice status = %d, want %d", response.Code, http.StatusCreated)
	}

	var created invoiceResponse
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	issueRequest := httptest.NewRequest(http.MethodPost, "/invoice/"+created.ID+"/issue", nil)
	issueResponse := httptest.NewRecorder()
	router.ServeHTTP(issueResponse, issueRequest)
	if issueResponse.Code != http.StatusOK {
		t.Fatalf("POST /invoice/{id}/issue status = %d, want %d; body=%s", issueResponse.Code, http.StatusOK, issueResponse.Body.String())
	}
	var issued invoiceResponse
	if err := json.Unmarshal(issueResponse.Body.Bytes(), &issued); err != nil {
		t.Fatalf("decode issue response: %v", err)
	}
	if issued.Status != "issued" {
		t.Fatalf("issued status = %q, want issued", issued.Status)
	}
}
