package orders

import "encoding/json"

type Summary struct {
	Number        string `json:"number"`
	Stage         string `json:"stage"`
	PaymentStatus string `json:"paymentStatus"`
}

type Detail struct {
	Summary
	Currency           string      `json:"currency"`
	Payer              Payer       `json:"payer"`
	Items              []Item      `json:"items"`
	ProcessedCount     int64       `json:"processedCount"`
	TotalCount         int64       `json:"totalCount"`
	TotalKopecks       json.Number `json:"totalKopecks"`
	TotalIsPreliminary bool        `json:"totalIsPreliminary"`
	HasIssuedInvoice   bool        `json:"-"`
}

type Payer struct {
	Name    string  `json:"name"`
	INN     string  `json:"inn"`
	KPP     *string `json:"kpp"`
	Address string  `json:"address"`
	Email   *string `json:"email"`
}

type Item struct {
	ID               int64        `json:"id"`
	LineNumber       int32        `json:"lineNumber"`
	ClientName       string       `json:"clientName"`
	Quantity         json.Number  `json:"quantity"`
	Unit             string       `json:"unit"`
	Status           string       `json:"status"`
	SupplierName     *string      `json:"supplierName"`
	SupplierSKU      *string      `json:"supplierSku"`
	UnitPriceKopecks *int64       `json:"unitPriceKopecks"`
	LineTotalKopecks *json.Number `json:"lineTotalKopecks"`
	ShippingETA      *string      `json:"shippingEta"`
}
