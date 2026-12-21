# Imazeo for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/Imazeohq/imazeo-go.svg)](https://pkg.go.dev/github.com/Imazeohq/imazeo-go)
[![Release](https://img.shields.io/github/v/release/Imazeohq/imazeo-go)](https://github.com/Imazeohq/imazeo-go/releases/latest)
[![SDK verification](https://github.com/Imazeohq/imazeo-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Imazeohq/imazeo-go/actions/workflows/ci.yml)
[![MIT license](https://img.shields.io/github/license/Imazeohq/imazeo-go)](https://github.com/Imazeohq/imazeo-go/blob/main/LICENSE)

Use the official Imazeo Go SDK on a server to transform images, work with PDFs, render documents and websites, and generate QR codes and barcodes. The module requires Go 1.22 or later and uses only the Go standard library.

[SDK documentation](https://imazeo.com/docs/sdks/) · [Integration guide](GUIDE.md) · [API reference](https://imazeo.com/docs/api-reference/) · [Examples](examples/) · [Release history](CHANGELOG.md)

## Generate a QR code

Add the module to your Go project.

```sh
go get github.com/Imazeohq/imazeo-go@latest
```

Create a [project API key](https://app.imazeo.com/api-keys/) and provide it to the server as `IMAZEO_API_KEY`. Keep the key out of source control, browser code and distributed binaries.

Save this program as `main.go` and run `go run .` in a directory without an existing `qr.png`. Generation uses project credits.

```go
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
	code, err := client.QR.Generate(context.Background(), imazeo.QRGenerateInput{
		Content: "https://imazeo.com/docs/", Format: "png", Size: 384,
	})
	if err != nil {
		log.Fatal(err)
	}
	file, err := os.OpenFile("qr.png", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		log.Fatal(err)
	}
	_, err = file.Write(code.Data)
	closeErr := file.Close()
	if err != nil {
		log.Fatal(err)
	}
	if closeErr != nil {
		log.Fatal(closeErr)
	}
	fmt.Println("Saved qr.png", code.RequestID)
}
```

Reuse the client across goroutines for the same key. It resolves the project through `GET /v1/api-key/context` and caches the ID. Every operation accepts a `context.Context` for cancellation and deadlines.

## Choose a workflow

| Task | Start with |
| --- | --- |
| Upload and resize a photo | `Images.Upload` and `Transforms.Create` |
| Inspect a document or render pages | `PDF.Info`, `PDF.Render` and `PDF.Extract` |
| Render Office files or a public website as images | `Conversions.Capabilities` and `Credits.Quote` |
| Generate codes or manage editable destinations | `QR.Generate`, `Barcodes.Generate` and `DynamicCodes.Capabilities` |
| Recover interrupted work | `Operations.Lookup` and `Operations.Result` |
| Find and retrieve stored files | `Outputs.List` and `Artifacts.Download` |

For version-specific methods, open the [Go reference](https://pkg.go.dev/github.com/Imazeohq/imazeo-go) for the version reported by `go list -m github.com/Imazeohq/imazeo-go`. The integration guide and example projects follow their Git checkout.

## Troubleshooting

Use `errors.As` to inspect `*imazeo.Error`. Record the status, code and request ID when available. Keep credentials, URLs with sensitive parameters, files and passwords out of logs. Check interrupted processing before submitting it again. See [API errors](https://imazeo.com/docs/errors/).

[MIT license](LICENSE)
