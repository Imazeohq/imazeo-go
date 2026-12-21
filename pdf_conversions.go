package imazeo

import (
	"context"
	"encoding/json"
	"fmt"
)

// CaptureHTML renders HTML and CSS directly to image bytes.
func (r *ConversionsResource) CaptureHTML(ctx context.Context, input HTMLCaptureInput, processing ...ProcessingOptions) (*BinaryResult, error) {
	path, err := r.path(ctx, []string{"tools", "html", "capture"}, nil)
	if err != nil {
		return nil, err
	}
	return r.http.requestBinary(ctx, "POST", path, input, processingHeaders(processing), r.http.config.pdfTO)
}

func (r *PDFResource) fromJSON(ctx context.Context, parts []string, input any, processing []ProcessingOptions) (*PDFDocumentResult, error) {
	path, err := r.path(ctx, parts, nil)
	if err != nil {
		return nil, err
	}
	return decodePDF(r.http.requestMedia(ctx, "POST", path, input, processingHeaders(processing), r.http.config.pdfTO))
}

// HTMLToPDF renders embedded HTML and CSS to a PDF.
func (r *PDFResource) HTMLToPDF(ctx context.Context, input HTMLPDFInput, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.fromJSON(ctx, pdfRoute("html-to-pdf"), input, processing)
}

// WebsiteToPDF renders a public URL to a PDF.
func (r *PDFResource) WebsiteToPDF(ctx context.Context, input WebsitePDFInput, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.fromJSON(ctx, pdfRoute("website-to-pdf"), input, processing)
}

// ImageToPDF creates a PDF from a stored image or a public image URL.
func (r *PDFResource) ImageToPDF(ctx context.Context, input ImagePDFInput, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	if (input.ImageID == "") == (input.URL == "") {
		return nil, fmt.Errorf("provide exactly one image ID or URL")
	}
	if input.Transform != nil && (input.Transform.Format != "" || input.Transform.Quality != nil) {
		return nil, fmt.Errorf("image-to-PDF does not accept format or quality")
	}
	return r.fromJSON(ctx, []string{"transforms", "pdf"}, input, processing)
}

func (r *PDFResource) office(ctx context.Context, engine string, data []byte, source any, pdf *PDFLayout, processing []ProcessingOptions) (*PDFDocumentResult, error) {
	fields := map[string]string{}
	if pdf != nil {
		encoded, err := json.Marshal(pdf)
		if err != nil {
			return nil, err
		}
		fields["pdf"] = string(encoded)
	}
	file := prepareBytes(data, nil, "document."+engine, "application/octet-stream")
	return r.edit(ctx, engine+"-to-pdf", []multipartFile{file}, source, fields, processing)
}

// DOCXToPDF renders a Word document directly to a PDF.
func (r *PDFResource) DOCXToPDF(ctx context.Context, data []byte, source *DOCXPDFOptions, pdf *PDFLayout, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.office(ctx, "docx", data, source, pdf, processing)
}

// XLSXToPDF keeps spreadsheet source settings separate from PDF output layout.
func (r *PDFResource) XLSXToPDF(ctx context.Context, data []byte, source *XLSXPDFOptions, pdf *PDFLayout, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.office(ctx, "xlsx", data, source, pdf, processing)
}

// PPTXToPDF renders a presentation directly to a PDF.
func (r *PDFResource) PPTXToPDF(ctx context.Context, data []byte, source *PPTXPDFOptions, pdf *PDFLayout, processing ...ProcessingOptions) (*PDFDocumentResult, error) {
	return r.office(ctx, "pptx", data, source, pdf, processing)
}
