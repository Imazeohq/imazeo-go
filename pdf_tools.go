package imazeo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

func pdfRoute(action string) []string {
	return append([]string{"tools", "pdf"}, strings.Split(action, "/")...)
}

func pdfFile(data []byte) multipartFile {
	return prepareBytes(data, nil, "document.pdf", "application/pdf")
}

func pdfRead[T any](r *PDFResource, ctx context.Context, action string, data []byte, query any, processing []ProcessingOptions) (*T, error) {
	path, err := r.path(ctx, pdfRoute(action), query)
	if err != nil {
		return nil, err
	}
	raw, meta, err := r.http.requestMultipartJSON(ctx, "POST", path, []multipartFile{pdfFile(data)}, nil, nil, r.http.config.pdfTO, processingHeaders(processing))
	if err != nil {
		return nil, err
	}
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, newNetworkError("invalid PDF response", err, meta.RequestID)
	}
	return &result, nil
}

// MetadataSource reads current PDF metadata before editing.
func (r *PDFResource) MetadataSource(ctx context.Context, data []byte) (*PDFMetadataSource, error) {
	return pdfRead[PDFMetadataSource](r, ctx, "metadata/source", data, nil, nil)
}

// FormFieldsSource lists form fields, choices and editability.
func (r *PDFResource) FormFieldsSource(ctx context.Context, data []byte) (*PDFFormSource, error) {
	return pdfRead[PDFFormSource](r, ctx, "form-fields/source", data, nil, nil)
}

// Thumbnails returns a page overview for organizing a document.
func (r *PDFResource) Thumbnails(ctx context.Context, data []byte) (*PDFThumbnails, error) {
	return pdfRead[PDFThumbnails](r, ctx, "organize/thumbnails", data, nil, nil)
}

// CropSource renders a one-based page for crop selection.
func (r *PDFResource) CropSource(ctx context.Context, data []byte, page int) (*PDFPageSource, error) {
	return pdfRead[PDFPageSource](r, ctx, "crop/source", data, map[string]int{"page": page}, nil)
}

// RedactSource renders a one-based page for redaction selection.
func (r *PDFResource) RedactSource(ctx context.Context, data []byte, page int) (*PDFPageSource, error) {
	return pdfRead[PDFPageSource](r, ctx, "redact/source", data, map[string]int{"page": page}, nil)
}

func pageRanges(ranges string) map[string]string {
	q := map[string]string{}
	if ranges != "" {
		q["ranges"] = ranges
	}
	return q
}

// Images returns decoded PNG files from the selected pages.
func (r *PDFResource) Images(ctx context.Context, data []byte, ranges string, processing ...ProcessingOptions) (*PDFImages, error) {
	return pdfRead[PDFImages](r, ctx, "images", data, pageRanges(ranges), processing)
}

// Split returns individual pages when ranges is empty or one PDF for each range.
func (r *PDFResource) Split(ctx context.Context, data []byte, ranges string, processing ...ProcessingOptions) (*PDFSplit, error) {
	q := pageRanges(ranges)
	q["splitMode"] = "pages"
	if ranges != "" {
		q["splitMode"] = "ranges"
	}
	return pdfRead[PDFSplit](r, ctx, "split", data, q, processing)
}

func (r *PDFResource) download(ctx context.Context, action string, files []multipartFile, query any, fields map[string]string, processing []ProcessingOptions) (*BinaryResult, error) {
	path, err := r.path(ctx, pdfRoute(action), query)
	if err != nil {
		return nil, err
	}
	bin, _, _, err := r.http.requestMultipartBinary(ctx, "POST", path, files, fields, r.http.config.pdfTO, processingHeaders(processing))
	if err == nil && bin == nil {
		return nil, fmt.Errorf("expected binary output from PDF %s", action)
	}
	return bin, err
}

// Text extracts UTF-8 text. An empty ranges string selects the full document.
func (r *PDFResource) Text(ctx context.Context, data []byte, ranges string, processing ...ProcessingOptions) (*BinaryResult, error) {
	return r.download(ctx, "text", []multipartFile{pdfFile(data)}, pageRanges(ranges), nil, processing)
}

// Compress accepts lossless, balanced or strong compression.
func (r *PDFResource) Compress(ctx context.Context, data []byte, level string, processing ...ProcessingOptions) (*BinaryResult, error) {
	q := map[string]string{}
	if level != "" {
		q["level"] = level
	}
	return r.download(ctx, "compress", []multipartFile{pdfFile(data)}, q, nil, processing)
}

// Organize builds a PDF in the requested page order with clockwise quarter turns.
func (r *PDFResource) Organize(ctx context.Context, files [][]byte, pages []PDFPageEdit, processing ...ProcessingOptions) (*BinaryResult, error) {
	if len(files) < 1 || len(files) > 10 || len(pages) == 0 {
		return nil, fmt.Errorf("provide 1 to 10 PDFs and at least one page")
	}
	layout := make([]string, len(pages))
	for i, page := range pages {
		if page.Source < 0 || page.Source > len(files) || page.Page < 1 || page.Rotation < 0 || page.Rotation > 270 || page.Rotation%90 != 0 {
			return nil, fmt.Errorf("invalid source, page or rotation at layout entry %d", i+1)
		}
		layout[i] = fmt.Sprintf("%d:%d", page.Page, page.Rotation)
		if page.Source > 1 {
			layout[i] = fmt.Sprintf("%d/%s", page.Source, layout[i])
		}
	}
	uploads := make([]multipartFile, len(files))
	for i, file := range files {
		uploads[i] = prepareBytes(file, nil, fmt.Sprintf("file-%d.pdf", i+1), "application/pdf")
	}
	return r.download(ctx, "organize", uploads, map[string]string{"layout": strings.Join(layout, ",")}, nil, processing)
}

// Protect encrypts a PDF using a password sent as a multipart field.
func (r *PDFResource) Protect(ctx context.Context, data []byte, password string, processing ...ProcessingOptions) (*BinaryResult, error) {
	return r.download(ctx, "protect", []multipartFile{pdfFile(data)}, nil, map[string]string{"password": password}, processing)
}

// Unlock removes PDF encryption. Restricted files require the owner password.
func (r *PDFResource) Unlock(ctx context.Context, data []byte, password string, processing ...ProcessingOptions) (*BinaryResult, error) {
	return r.download(ctx, "unlock", []multipartFile{pdfFile(data)}, nil, map[string]string{"password": password}, processing)
}
