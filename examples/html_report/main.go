package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/Imazeohq/imazeo-go"
)

func main() {
	client, err := imazeo.New(imazeo.WithAPIKey(os.Getenv("IMAZEO_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	report, err := client.PDF.HTMLToPDF(ctx, imazeo.HTMLPDFInput{
		PDFLayout: imazeo.PDFLayout{PaperSize: "A4"},
		HTML: `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Print stock</title></head>
<body>
  <h1>Print stock</h1>
  <table>
    <thead><tr><th>Paper</th><th>Sheets on hand</th></tr></thead>
    <tbody>
      <tr><td>A4 matte</td><td>320</td></tr>
      <tr><td>A3 gloss</td><td>150</td></tr>
    </tbody>
  </table>
</body>
</html>`,
		CSS: `body { font: 12pt sans-serif; color: #152746; }
table { width: 100%; border-collapse: collapse; }
th, td { text-align: left; padding: 8pt; border-bottom: 1pt solid #b9c7da; }
th:last-child, td:last-child { text-align: right; }`,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := save("inventory.pdf", report.PDF); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Saved inventory.pdf", report.RequestID)
}

func save(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
