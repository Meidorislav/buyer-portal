package invoices

import "embed"

//go:embed pdf/*.pdf
var documents embed.FS

func ReadPDF(fileKey string) ([]byte, error) {
	return documents.ReadFile("pdf/" + fileKey)
}
