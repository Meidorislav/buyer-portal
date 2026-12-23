package invoices

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestGeneratePDF(t *testing.T) {
	doc := Document{
		Number: "DEMO-853935", OrderNumber: "853935", Currency: "RUB",
		IssuedAt:  time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC),
		PayerName: "ООО Учебный покупатель", PayerINN: "0000000000", PayerAddress: "Учебный адрес, дом 0",
		TotalKopecks: 4502,
		Items: []DocumentItem{{
			LineNumber: 1, Name: strings.Repeat("Труба для наружной канализации ", 80),
			Quantity: "1.500", Unit: "м", UnitPriceKopecks: 3001, LineTotalKopecks: 4502,
		}},
	}
	pdf, err := GeneratePDF(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		t.Error("invalid PDF header or trailer")
	}
}

func TestFormatMoney(t *testing.T) {
	for _, test := range []struct {
		kopecks int64
		want    string
	}{
		{0, "0,00"}, {1, "0,01"}, {4502, "45,02"}, {2370400, "23 704,00"},
		{9223372036854775807, "92 233 720 368 547 758,07"},
	} {
		if got := formatMoney(test.kopecks); got != test.want {
			t.Errorf("formatMoney(%d) = %q, want %q", test.kopecks, got, test.want)
		}
	}
}
