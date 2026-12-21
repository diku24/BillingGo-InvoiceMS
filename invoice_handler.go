package main

import (
	"net/http"

	"InvoiceMS/service"
	"github.com/gin-gonic/gin"
)

type invoiceRequest struct {
	CustomerID string               `json:"customer_id"`
	Currency   string               `json:"currency"`
	Items      []invoiceItemRequest `json:"items"`
}

type invoiceItemRequest struct {
	Quantity       int64 `json:"quantity"`
	UnitPriceMinor int64 `json:"unit_price_minor"`
	TaxRateBPS     int64 `json:"tax_rate_bps"`
	DiscountMinor  int64 `json:"discount_minor"`
}

type invoiceItemResponse struct {
	Quantity       int64 `json:"quantity"`
	UnitPriceMinor int64 `json:"unit_price_minor"`
	TaxRateBPS     int64 `json:"tax_rate_bps"`
	DiscountMinor  int64 `json:"discount_minor"`
}

type invoiceResponse struct {
	ID            string                `json:"invoice_id"`
	CustomerID    string                `json:"customer_id"`
	Currency      string                `json:"currency"`
	Items         []invoiceItemResponse `json:"items"`
	SubtotalMinor int64                 `json:"subtotal_minor"`
	DiscountMinor int64                 `json:"discount_minor"`
	TaxMinor      int64                 `json:"tax_minor"`
	TotalMinor    int64                 `json:"total_minor"`
	Status        service.InvoiceStatus `json:"status"`
}

type invoiceHandler struct {
	repository *invoiceRepository
}

func newInvoiceHandler(repository *invoiceRepository) *invoiceHandler {
	return &invoiceHandler{repository: repository}
}

func (handler *invoiceHandler) registerRoutes(router *gin.Engine) {
	router.GET("/invoice", handler.list)
	router.POST("/invoice", handler.create)
	router.GET("/invoice/:id", handler.get)
	router.PUT("/invoice/:id", handler.update)
	router.DELETE("/invoice/:id", handler.delete)
	router.POST("/invoice/:id/issue", handler.issue)
}

func (handler *invoiceHandler) list(context *gin.Context) {
	invoices := handler.repository.list()
	response := make([]invoiceResponse, 0, len(invoices))
	for _, invoice := range invoices {
		response = append(response, toInvoiceResponse(invoice))
	}
	context.JSON(http.StatusOK, response)
}

func (handler *invoiceHandler) create(context *gin.Context) {
	var request invoiceRequest
	if err := context.ShouldBindJSON(&request); err != nil {
		writeInvoiceError(context, http.StatusBadRequest, "request body must be valid JSON")
		return
	}

	invoice, err := service.NewDraftInvoice(request.CustomerID, request.Currency, toServiceItems(request.Items))
	if err != nil {
		writeInvoiceError(context, http.StatusBadRequest, err.Error())
		return
	}
	stored := handler.repository.create(invoice)
	context.JSON(http.StatusCreated, toInvoiceResponse(stored))
}

func (handler *invoiceHandler) get(context *gin.Context) {
	stored, ok := handler.repository.get(context.Param("id"))
	if !ok {
		writeInvoiceError(context, http.StatusNotFound, "invoice not found")
		return
	}
	context.JSON(http.StatusOK, toInvoiceResponse(stored))
}

func (handler *invoiceHandler) update(context *gin.Context) {
	id := context.Param("id")

	var request invoiceRequest
	if err := context.ShouldBindJSON(&request); err != nil {
		writeInvoiceError(context, http.StatusBadRequest, "request body must be valid JSON")
		return
	}
	invoice, err := service.NewDraftInvoice(request.CustomerID, request.Currency, toServiceItems(request.Items))
	if err != nil {
		writeInvoiceError(context, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := handler.repository.updateDraft(id, invoice)
	if err != nil {
		writeInvoiceRepositoryError(context, err)
		return
	}
	context.JSON(http.StatusOK, toInvoiceResponse(updated))
}

func (handler *invoiceHandler) delete(context *gin.Context) {
	if !handler.repository.delete(context.Param("id")) {
		writeInvoiceError(context, http.StatusNotFound, "invoice not found")
		return
	}
	context.Status(http.StatusNoContent)
}

func (handler *invoiceHandler) issue(context *gin.Context) {
	updated, err := handler.repository.issue(context.Param("id"))
	if err != nil {
		writeInvoiceRepositoryError(context, err)
		return
	}
	context.JSON(http.StatusOK, toInvoiceResponse(updated))
}

func toInvoiceResponse(stored storedInvoice) invoiceResponse {
	items := make([]invoiceItemResponse, 0, len(stored.Invoice.Items))
	for _, item := range stored.Invoice.Items {
		items = append(items, invoiceItemResponse{
			Quantity:       item.Quantity,
			UnitPriceMinor: item.UnitPriceMinor,
			TaxRateBPS:     item.TaxRateBPS,
			DiscountMinor:  item.DiscountMinor,
		})
	}

	return invoiceResponse{
		ID:            stored.ID,
		CustomerID:    stored.Invoice.CustomerID,
		Currency:      stored.Invoice.Currency,
		Items:         items,
		SubtotalMinor: stored.Invoice.Totals.SubtotalMinor,
		DiscountMinor: stored.Invoice.Totals.DiscountMinor,
		TaxMinor:      stored.Invoice.Totals.TaxMinor,
		TotalMinor:    stored.Invoice.Totals.TotalMinor,
		Status:        stored.Invoice.Status,
	}
}

func toServiceItems(items []invoiceItemRequest) []service.LineItem {
	converted := make([]service.LineItem, 0, len(items))
	for _, item := range items {
		converted = append(converted, service.LineItem{
			Quantity:       item.Quantity,
			UnitPriceMinor: item.UnitPriceMinor,
			TaxRateBPS:     item.TaxRateBPS,
			DiscountMinor:  item.DiscountMinor,
		})
	}
	return converted
}

func writeInvoiceRepositoryError(context *gin.Context, err error) {
	switch err {
	case errInvoiceNotFound:
		writeInvoiceError(context, http.StatusNotFound, "invoice not found")
	case errInvoiceNotDraft:
		writeInvoiceError(context, http.StatusConflict, "only draft invoices can be changed")
	default:
		writeInvoiceError(context, http.StatusInternalServerError, "invoice operation failed")
	}
}

func writeInvoiceError(context *gin.Context, status int, message string) {
	context.JSON(status, gin.H{"error": message})
}
