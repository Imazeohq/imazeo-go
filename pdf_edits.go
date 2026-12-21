package imazeo

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

func decodePDF(bin *BinaryResult, raw json.RawMessage, meta responseMeta, err error) (*PDFDocumentResult, error) {
	if err != nil {
		return nil, err
	}
	if bin != nil {
		return &PDFDocumentResult{PDF: bin.Data, RequestID: bin.RequestID}, nil
	}
	var result PDFDocumentResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, newNetworkError("invalid PDF preview", err, meta.RequestID)
	}
	if len(result.PDF) == 0 {
		return nil, newNetworkError("missing PDF in preview", nil, meta.RequestID)
	}
	result.RequestID = meta.RequestID
	return &result, nil
}

func (r *PDFResource) edit(ctx context.Context, action string, files []multipartFile, query any, fields map[string]string, processing []ProcessingOptions) (*PDFDocumentResult, error) {
	path, err := r.path(ctx, pdfRoute(action), query)
	if err != nil {
		return nil, err
	}
	return decodePDF(r.http.requestMultipartBinary(ctx, "POST", path, files, fields, r.http.config.pdfTO, processingHeaders(processing)))
}

// Metadata replaces selected fields, preserving omitted values.
func (r *PDFResource) Metadata(ctx context.Context, data []byte, metadata PDFMetadata, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	fields := map[string]string{}
	for key, value := range map[string]*string{"title": metadata.Title, "author": metadata.Author, "subject": metadata.Subject, "keywords": metadata.Keywords} {
		if value != nil {
			fields[key] = *value
		}
	}
	return r.edit(ctx, "metadata", []multipartFile{pdfFile(data)}, map[string]bool{"preview": preview}, fields, processing)
}

// FormFields updates editable AcroForm fields by name.
func (r *PDFResource) FormFields(ctx context.Context, data []byte, changes []PDFFormChange, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	values, err := json.Marshal(changes)
	if err != nil {
		return nil, err
	}
	return r.edit(ctx, "form-fields", []multipartFile{pdfFile(data)}, map[string]bool{"preview": preview}, map[string]string{"values": string(values)}, processing)
}

// OCR adds searchable text to the selected pages.
func (r *PDFResource) OCR(ctx context.Context, data []byte, opts PDFOCROptions, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.edit(ctx, "ocr", []multipartFile{pdfFile(data)}, opts, nil, processing)
}

// PDFA converts a document to PDF/A part 1, 2 or 3.
func (r *PDFResource) PDFA(ctx context.Context, data []byte, part int, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.edit(ctx, "pdfa", []multipartFile{pdfFile(data)}, map[string]any{"preview": preview, "part": part}, nil, processing)
}

// Flatten flattens forms, annotations or both.
func (r *PDFResource) Flatten(ctx context.Context, data []byte, target string, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	q := map[string]any{"preview": preview}
	if target != "" {
		q["target"] = target
	}
	return r.edit(ctx, "flatten", []multipartFile{pdfFile(data)}, q, nil, processing)
}

// Repair rebuilds a PDF with an optional page preview.
func (r *PDFResource) Repair(ctx context.Context, data []byte, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.edit(ctx, "repair", []multipartFile{pdfFile(data)}, map[string]bool{"preview": preview}, nil, processing)
}

// Watermark places text or a supplied image on selected pages.
func (r *PDFResource) Watermark(ctx context.Context, data []byte, opts PDFWatermarkOptions, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	if (opts.Text == "") == (len(opts.Image) == 0) {
		return nil, fmt.Errorf("provide exactly one watermark text or image")
	}
	q := pageRanges(opts.Ranges)
	if opts.Preview {
		q["preview"] = "true"
	}
	if opts.Position != "" {
		q["position"] = opts.Position
	}
	if opts.Opacity != 0 {
		q["opacity"] = strconv.Itoa(opts.Opacity)
	}
	if opts.Rotation != nil {
		q["rotation"] = strconv.Itoa(*opts.Rotation)
	}
	files := []multipartFile{pdfFile(data)}
	fields := map[string]string{}
	if opts.Text != "" {
		if opts.Size != 0 {
			return nil, fmt.Errorf("size applies only to image watermarks")
		}
		q["type"] = "text"
		fields["text"] = opts.Text
		if opts.Font != "" {
			q["font"] = opts.Font
		}
		if opts.FontSize != 0 {
			q["fontSize"] = strconv.Itoa(opts.FontSize)
		}
		if opts.Color != "" {
			q["color"] = opts.Color
		}
	} else {
		if opts.Font != "" || opts.FontSize != 0 || opts.Color != "" {
			return nil, fmt.Errorf("font and color apply only to text watermarks")
		}
		q["type"] = "image"
		if opts.Size != 0 {
			q["size"] = strconv.Itoa(opts.Size)
		}
		image := prepareBytes(opts.Image, opts.ImageOptions, "watermark.png", "image/png")
		image.FieldName = "image"
		files = append(files, image)
	}
	return r.edit(ctx, "watermark", files, q, fields, processing)
}

// PageNumbers adds page numbers with optional ranges and styling.
func (r *PDFResource) PageNumbers(ctx context.Context, data []byte, opts PDFPageNumbersOptions, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.edit(ctx, "page-numbers", []multipartFile{pdfFile(data)}, opts, nil, processing)
}

// Crop changes the visible area of the selected pages.
func (r *PDFResource) Crop(ctx context.Context, data []byte, box PDFBox, ranges string, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	q := pageRanges(ranges)
	q["cropBox"] = fmt.Sprintf("%d,%d,%d,%d", box.Left, box.Top, box.Right, box.Bottom)
	if preview {
		q["preview"] = "true"
	}
	return r.edit(ctx, "crop", []multipartFile{pdfFile(data)}, q, nil, processing)
}

// Redact applies page-specific redaction boxes.
func (r *PDFResource) Redact(ctx context.Context, data []byte, boxes []PDFRedactionBox, preview bool, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	encoded, err := json.Marshal(boxes)
	if err != nil {
		return nil, err
	}
	return r.edit(ctx, "redact", []multipartFile{pdfFile(data)}, map[string]bool{"preview": preview}, map[string]string{"boxes": string(encoded)}, processing)
}

// Resize scales the selected pages to standard or custom dimensions.
func (r *PDFResource) Resize(ctx context.Context, data []byte, opts PDFResizeOptions, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	if opts.PageSize == "custom" {
		if opts.WidthMM <= 0 || opts.HeightMM <= 0 || opts.Orientation != "" {
			return nil, fmt.Errorf("custom sizes require width and height without orientation")
		}
	} else if opts.WidthMM != 0 || opts.HeightMM != 0 || (opts.PageSize != "A4" && opts.PageSize != "Letter") {
		return nil, fmt.Errorf("choose A4, Letter or custom with dimensions")
	}
	return r.edit(ctx, "resize", []multipartFile{pdfFile(data)}, opts, nil, processing)
}
