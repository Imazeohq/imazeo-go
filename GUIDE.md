# Imazeo Go integration guide

Use this guide with the source at the same Git tag. For installation, see the [quickstart](README.md). The [Go reference](https://pkg.go.dev/github.com/Imazeohq/imazeo-go) documents exported types by version. Check the [API reference](https://imazeo.com/docs/api-reference/) for endpoint limits and permissions.

## Run a workflow

Set `IMAZEO_API_KEY` through your server environment. Run these commands from the repository root. They call the API and can consume credits. Move any existing output files before running them. Each program creates its outputs exclusively.

| Command | Result |
| --- | --- |
| `go run ./examples/qr` | Write a PNG code for the Imazeo documentation to `qr.png`. |
| `go run ./examples/upload_transform photo.jpg` | Upload a JPEG, PNG or WebP and write `out.webp`. The original stays in the project. |
| `go run ./examples/pdf_pages delivery-note.pdf` | Add page numbers and write `numbered.pdf` and a preview PNG when available. Use the [two-page delivery note](https://imazeo.com/examples/assets/delivery-note.pdf) or your own PDF. |
| `go run ./examples/html_report` | Render a self-contained HTML table and CSS into `inventory.pdf`. |

## Client lifetime and credentials

- Use one long-lived client per project key. The SDK sends `X-API-Key` to `https://api.imazeo.com`. Provide `WithProjectID` only when you know the key’s project. Otherwise the first project request resolves and caches it. `Context.Get` returns `ProjectID` and `KeyID`.
- Pass the calling request’s context through your application. The default timeouts are 30 seconds for lightweight calls, 60 seconds for general requests and 120 seconds for PDF tools and direct HTML capture. Configure `WithLightTimeout`, `WithTimeout` or `WithPDFTimeout` as needed.
- `WithHTTPClient` accepts an existing client. The SDK disables redirects for its own requests and leaves the caller’s client unchanged. A shorter HTTP client timeout or context deadline takes precedence.
- Uploads and responses are buffered in memory. Pass file bytes and, where supported, `UploadOptions` for the filename and content type. The SDK builds multipart data and supplies upload lengths where required.

## Quotes, job submission and recovery

Use a matching quote for the project and operation. Request one unit except for `pdf.render`, where units equal the selected page count. Set `Remote` to a pointer to true for URL input to `image.transform` or `image.to-pdf`. Check `Credits` and `ExpiresAt` before submitting.

Office and website **image jobs** require both a quote ID and an idempotency key. Check `Conversions.Capabilities` for enabled engines and limits. This complete program submits a website capture with a UUIDv4 key.

```go
package main

import (
	"context"
	"crypto/rand"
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
	quote, err := client.Credits.Quote(ctx, imazeo.CreditQuoteInput{
		Kind: imazeo.QuoteWebsiteCapture, Units: 1,
	})
	if err != nil {
		log.Fatal(err)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		log.Fatal(err)
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	key := fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
	mode, format := "viewport", "png"
	job, err := client.Conversions.Website(ctx, "https://imazeo.com/",
		imazeo.ProcessingOptions{QuoteID: quote.ID, IdempotencyKey: key},
		&imazeo.WebsiteOptions{Mode: &mode, Format: &format})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(job.ID, job.Status)
}
```

For Office image jobs, use `Conversions.DOCX`, `XLSX` or `PPTX` with file bytes and `QuoteDOCXRender`, `QuoteXLSXRender` or `QuotePPTXRender`.

1. Store the operation kind and key with the work before submission. Use a new key for changed inputs. The SDK does not retry mutations automatically.
2. For an interrupted conversion job submission, use `Conversions.Lookup(ctx, key)`. Poll `Conversions.Get` with bounded backoff until `completed`, `failed` or `cancelled`. Use `Conversions.Cancel` to request cancellation.
3. Download a completed job through `Conversions.Download` or save it as an artifact with `Conversions.Save` before expiry.

For other priced tools, pass `ProcessingOptions` as the final argument to send `X-Quote-ID` and `Idempotency-Key`. When `ReplayEnabled` is true, recover interrupted processing through `Operations.Lookup` using `ProcessingLookupInput{Kind: kind, Key: key}`. Check `State`, `HasResult` and `ResultExpiresAt` with `Operations.Get`. `Operations.Result` returns a binary result or unwrapped JSON data plus an error.

## Images and codes

| Task | Method and inputs |
| --- | --- |
| Manage originals | `Images.Upload` returns an image ID. Use it with `Get`, `Download` or `Delete`. Filter `Images.List` by filename prefix with `PageParams.Q`. |
| Transform an image | Supply exactly one of `TransformRequest.ImageID` and `URL`. Choose `TransformModeEphemeral` for output bytes without a stored transform. |
| Reuse cached bytes | Pass the prior ETag through `DownloadOptions.IfNoneMatch` to `Transforms.Download`. Reuse your cached file if `NotModified` is true. |
| Create a static code | `QR.Generate` takes content. `Barcodes.Generate` takes type and content. Both support PNG and SVG. |
| Create an editable QR | Check `DynamicCodes.Capabilities`, then call `DynamicCodes.Create` with a name, destination and UUIDv4. Encode the returned `RedirectURL` in the QR. |
| Update a destination | Use the current revision as `DynamicEditInput.ExpectedRevision` and a fresh UUIDv4 with `DynamicCodes.Update`. Saved QR options must encode the code’s redirect URL. |
| Review scans | `DynamicCodes.Analytics` returns metrics. `ExportAnalytics` returns CSV bytes. Keep these records private. |

## PDF tools

Pass PDF bytes as the first argument after the context. Page numbers start at 1. For `PDF.Render` and `PDF.Extract`, select `Pages` or a `RangeStart` and `RangeEnd` pair. Rendering defaults to page one and also accepts `All`. For one rendered page read `result.Binary.Data`. For multiple pages decode each `result.Pages` entry using `base64.StdEncoding.DecodeString(page.Data)`.

| Goal | Methods on `client.PDF` | Inputs and results |
| --- | --- | --- |
| Inspect | `Info`, `MetadataSource`, `FormFieldsSource` | Read dimensions, rotation, optional inspection details, editable metadata and form controls. |
| Rearrange | `Merge`, `Extract`, `Thumbnails`, `Organize` | Supply files in order. Each `PDFPageEdit` selects a one-based page and source, with a rotation of 0, 90, 180 or 270 degrees. A thumbnail can be nil. |
| Split | `Split` | Pass an empty range string for individual pages or grouped ranges such as `1-3,5`. Each part holds `Start`, `End` and decoded `PDF` bytes. |
| Extract content | `Text`, `Images` | Read UTF-8 text from `result.Data`. Each extracted image has dimensions, page number and decoded PNG bytes. |
| Edit fields | `Metadata`, `FormFields` | A nil metadata pointer preserves a field. A pointer to an empty string clears it. Send only editable form fields, using strings, booleans or export value slices. Use nil to clear a single dropdown or list choice. |
| Optimize | `Compress`, `Flatten`, `Repair` | Choose `lossless`, `balanced` or `strong` compression. Flatten `forms`, `annotations` or `both`. |
| Recognize text or archive | `OCR`, `PDFA` | OCR supports `eng`, `spa` or `fra` with `standard` or `high` quality. Choose PDF/A part 1, 2 or 3. |
| Add marks | `Watermark`, `PageNumbers` | Supply text or image bytes. Opacity is 1 to 100 percent. Page formats include `number`, `page` and `page-of-total`. |
| Change size | `CropSource`, `Crop`, `Resize` | Resize to `A4` or `Letter` with optional orientation, or `custom` with `WidthMM` and `HeightMM`. Scaling accepts `fit`, `fill` or `stretch`. |
| Remove sensitive content | `RedactSource`, `Redact` | Inspect a source PNG, supply boxes for each affected page and review the exported PDF. |
| Manage passwords | `Protect`, `Unlock` | Passwords travel in multipart fields. Restricted PDFs require the owner password to unlock. |

Crop and redaction boxes use integer edges in thousandths of the displayed page, measured from the upper left. Cropping changes the visible area. Use redaction to remove sensitive content.

### Preview an edit

Metadata, form changes, OCR, PDF/A, flattening, repair, watermarks, page numbering, cropping, resizing and redaction support previews. `PDFDocumentResult.PDF` holds the complete PDF in either mode. Save those bytes to avoid paying for another export. A preview also returns `PageCount` and can include PNG bytes in `FirstPage`. Check `PreviewPageNumber` when present.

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
	data, err := os.ReadFile("delivery-note.pdf")
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.PDF.PageNumbers(context.Background(), data, imazeo.PDFPageNumbersOptions{
		NumberFormat: "page-of-total", Position: "bottom-center", Preview: true,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d pages, %d PDF bytes, %d preview bytes\n",
		result.PageCount, len(result.PDF), len(result.FirstPage))
}
```

## Direct conversions

| Input | Method | Controls |
| --- | --- | --- |
| Office document | `PDF.DOCXToPDF`, `PDF.XLSXToPDF`, `PDF.PPTXToPDF` | Pass file bytes, matching source options and a separate `*PDFLayout`. Source paper settings for spreadsheets are independent of the output paper size. |
| HTML and CSS | `PDF.HTMLToPDF` or `Conversions.CaptureHTML` | Embed assets directly. Scripts and external network and file access are blocked. HTML capture returns image bytes. |
| Website | `PDF.WebsiteToPDF` | Provide a public URL. Use `Capture` for viewport, full page, element or clip selection. |
| Image | `PDF.ImageToPDF` | Supply a stored image ID or a public URL. Omit image format, quality and storage mode. |

Direct PDF conversions return `PDFDocumentResult` in one request. Set `PDFLayout.Preview` for a PNG preview. Layout controls include paper size, orientation, margins in millimeters and password. Use pointers for explicit zero margins or false boolean options.

## Storage, pagination and errors

- Image, transform, dynamic code, output and artifact lists return `Page[T]` with `Items`, `Page`, `Limit`, `Total`, `Pages` and `RequestID`. Request pages explicitly. `Conversions.List` returns a slice of jobs.
- Use `Outputs.SummaryWithScope(ctx, "generated")` and `Outputs.List(ctx, map[string]any{"scope": "generated"})` for generated files.
- Pass output bytes and `ArtifactSaveInput` to `Artifacts.Save`. Use the exact media type and kind. Save split PDFs individually with `ArtifactPDFSplit`, extracted PNGs with `ArtifactPDFImages` and text with `ArtifactPDFText` and `text/plain`. Supply `Password` for `ArtifactPDFProtect` and password-protected generated PDFs. Keep credentials and document contents out of `RequestSnapshot`.
- Inspect errors with `errors.As` and types such as `*imazeo.RateLimitError` or `*imazeo.NetworkError`. Use `errors.Is` for context cancellation. Record safe identifiers and error codes. Correct permission, credit and validation issues before resubmitting. See [API errors](https://imazeo.com/docs/errors/).
