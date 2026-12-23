package invoices

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type Document struct {
	Number       string
	OrderNumber  string
	Currency     string
	IssuedAt     time.Time
	PayerName    string
	PayerINN     string
	PayerKPP     *string
	PayerAddress string
	PayerEmail   *string
	TotalKopecks int64
	Items        []DocumentItem
}

type DocumentItem struct {
	LineNumber       int32
	Name             string
	Quantity         string
	Unit             string
	UnitPriceKopecks int64
	LineTotalKopecks int64
}

func GeneratePDF(invoice Document) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 18)
	pdf.SetTitle("Учебный счёт "+invoice.Number, true)
	pdf.SetCreationDate(invoice.IssuedAt)
	pdf.AddUTF8FontFromBytes("Go", "", goregular.TTF)
	pdf.AddUTF8FontFromBytes("Go", "B", gobold.TTF)
	pdf.SetFooterFunc(func() {
		pdf.SetY(-14)
		pdf.SetFont("Go", "", 9)
		pdf.SetTextColor(100, 110, 125)
		pdf.CellFormat(0, 5, fmt.Sprintf("Учебный документ  |  Страница %d", pdf.PageNo()), "", 0, "R", false, 0, "")
	})
	pdf.AddPage()
	pdf.SetTextColor(28, 43, 61)
	pdf.SetFont("Go", "B", 20)
	pdf.MultiCell(0, 9, "Учебный счёт "+invoice.Number, "", "L", false)
	pdf.SetFont("Go", "", 11)
	pdf.MultiCell(0, 6, "Заявка № "+invoice.OrderNumber, "", "L", false)
	pdf.MultiCell(0, 6, "Выставлен "+invoice.IssuedAt.Format("02.01.2006"), "", "L", false)
	pdf.Ln(3)
	pdf.SetFillColor(255, 242, 216)
	pdf.SetFont("Go", "B", 10)
	pdf.MultiCell(0, 7, "Образец для демонстрации. Реквизиты вымышлены.", "", "L", true)
	pdf.Ln(5)
	pdf.SetFont("Go", "", 11)
	pdf.MultiCell(0, 6, "Поставщик: ООО Учебный поставщик", "", "L", false)
	pdf.MultiCell(0, 6, "Плательщик: "+invoice.PayerName, "", "L", false)
	identifiers := "ИНН " + invoice.PayerINN
	if invoice.PayerKPP != nil {
		identifiers += " / КПП " + *invoice.PayerKPP
	}
	pdf.MultiCell(0, 6, identifiers, "", "L", false)
	pdf.MultiCell(0, 6, invoice.PayerAddress, "", "L", false)
	if invoice.PayerEmail != nil {
		pdf.MultiCell(0, 6, *invoice.PayerEmail, "", "L", false)
	}
	pdf.Ln(5)
	pdf.SetFillColor(224, 232, 241)
	pdf.SetFont("Go", "B", 12)
	pdf.MultiCell(0, 8, "Товарные позиции", "", "L", true)
	for _, item := range invoice.Items {
		pdf.Ln(3)
		pdf.SetFont("Go", "B", 10)
		pdf.MultiCell(0, 5, fmt.Sprintf("%d. %s", item.LineNumber, item.Name), "", "L", false)
		pdf.SetFont("Go", "", 10)
		quantity := item.Quantity
		if strings.Contains(quantity, ".") {
			quantity = strings.TrimRight(strings.TrimRight(quantity, "0"), ".")
			quantity = strings.ReplaceAll(quantity, ".", ",")
		}
		pdf.MultiCell(0, 5, fmt.Sprintf("%s %s  ×  %s %s     Сумма: %s %s",
			quantity, item.Unit, formatMoney(item.UnitPriceKopecks), invoice.Currency,
			formatMoney(item.LineTotalKopecks), invoice.Currency), "", "L", false)
	}
	pdf.Ln(6)
	pdf.SetFont("Go", "B", 14)
	pdf.MultiCell(0, 9, "Итого по счёту: "+formatMoney(invoice.TotalKopecks)+" "+invoice.Currency, "", "L", true)

	var output bytes.Buffer
	if err := pdf.Output(&output); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func formatMoney(kopecks int64) string {
	rubles := strconv.FormatInt(kopecks/100, 10)
	for i := len(rubles) - 3; i > 0; i -= 3 {
		rubles = rubles[:i] + " " + rubles[i:]
	}
	return fmt.Sprintf("%s,%02d", rubles, kopecks%100)
}
