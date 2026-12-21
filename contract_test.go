package imazeo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

type schema struct {
	Ref        string `json:"$ref"`
	Required   []string
	Properties map[string]struct{ Enum []any }
}

type operation struct {
	Parameters []struct {
		Name, In string
		Required bool
	}
	RequestBody *struct {
		Content map[string]struct{ Schema schema }
	}
}

type snapshot struct {
	Paths      map[string]map[string]operation
	Components struct{ Schemas map[string]schema }
}

func contract(t *testing.T) snapshot {
	t.Helper()
	b, err := os.ReadFile("openapi/backend.json")
	if err != nil {
		t.Fatal(err)
	}
	var s snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

const (
	testID      = "5a828a3c-12bc-4720-b967-b92bb62c7154"
	testProject = "2ff75a36-3385-47a3-b917-31b5c7d066b7"
	testKey     = "7d6432aa-11d8-418a-ab8a-702dc5de9562"
	testSite    = "https://imazeo.com/"
)

type contractTransport struct {
	t               *testing.T
	spec            snapshot
	seen            map[string]bool
	data            string
	query           map[string][]string
	fields          map[string]string
	files           map[string][]string
	checkProcessing bool
}

func (h *contractTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t := h.t
	if req.Body != nil {
		defer req.Body.Close()
	}
	if req.URL.Host != "api.imazeo.com" || req.Header.Get("X-API-Key") != "sdk-test" || req.Header.Get("Authorization") != "" {
		t.Fatal("unexpected authentication or host")
	}
	path := strings.NewReplacer(testProject, "{projectId}", testID, "{id}").Replace(req.URL.Path)
	method := strings.ToLower(req.Method)
	op, exists := h.spec.Paths[path][method]
	if !exists {
		t.Fatalf("unknown route %s %s", method, path)
	}
	h.seen[method+" "+path] = true
	h.query = req.URL.Query()
	allowed := map[string]bool{}
	for _, p := range op.Parameters {
		if p.In == "query" {
			allowed[p.Name] = true
			if p.Required && len(h.query[p.Name]) == 0 {
				t.Errorf("%s: missing query %s", path, p.Name)
			}
		}
		if p.In == "header" && p.Required && req.Header.Get(p.Name) == "" {
			t.Errorf("%s: missing header %s", path, p.Name)
		}
	}
	for name := range h.query {
		if !allowed[name] {
			t.Errorf("%s: unexpected query %s", path, name)
		}
	}
	if h.checkProcessing && (req.Header.Get("X-Quote-ID") != testID || req.Header.Get("Idempotency-Key") != testKey) {
		t.Errorf("%s: incorrect processing headers", path)
	}
	h.fields = map[string]string{}
	h.files = map[string][]string{}
	if op.RequestBody != nil {
		ct, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
		if err != nil {
			t.Fatal(err)
		}
		body, ok := op.RequestBody.Content[ct]
		if !ok {
			t.Fatalf("%s: unexpected content type %s", path, ct)
		}
		schema := body.Schema
		if ct == "multipart/form-data" {
			reader, err := req.MultipartReader()
			if err != nil {
				t.Fatal(err)
			}
			for {
				part, err := reader.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				b, err := io.ReadAll(part)
				if err != nil {
					t.Fatal(err)
				}
				if part.FileName() != "" {
					h.files[part.FormName()] = append(h.files[part.FormName()], string(b))
				} else {
					h.fields[part.FormName()] = string(b)
				}
			}
		} else {
			schema = h.spec.Components.Schemas[strings.TrimPrefix(schema.Ref, "#/components/schemas/")]
			var params map[string]json.RawMessage
			if err := json.NewDecoder(req.Body).Decode(&params); err != nil {
				t.Fatal(err)
			}
			for k, v := range params {
				h.fields[k] = string(v)
			}
		}
		for k := range h.fields {
			if _, ok := schema.Properties[k]; !ok {
				t.Errorf("%s: unexpected field %s", path, k)
			}
		}
		for k := range h.files {
			if _, ok := schema.Properties[k]; !ok {
				t.Errorf("%s: unexpected file %s", path, k)
			}
		}
		for _, k := range schema.Required {
			if _, ok := h.fields[k]; !ok && len(h.files[k]) == 0 {
				t.Errorf("%s: missing %s", path, k)
			}
		}
	}
	w := httptest.NewRecorder()
	w.Header().Set("X-Request-ID", "req-header")
	if h.data == "" {
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteString("binary")
	} else {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		fmt.Fprintf(w, `{"success":true,"data":%s,"meta":{"requestId":"req-json"}}`, h.data)
	}
	return w.Result(), nil
}

func TestProjectContract(t *testing.T) {
	h := &contractTransport{t: t, spec: contract(t), seen: map[string]bool{}, data: "{}"}
	c, err := New(WithAPIKey("sdk-test"), WithProjectID(testProject), WithHTTPClient(&http.Client{Transport: h}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	file := []byte("first")
	p := ProcessingOptions{QuoteID: testID, IdempotencyKey: testKey}
	ok := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ok(c.Context.Get(ctx))
	ok(c.Credits.Quote(ctx, CreditQuoteInput{Kind: QuotePDFInfo, Units: 1}))
	ok(c.Operations.Get(ctx, testID))
	ok(c.Operations.Lookup(ctx, ProcessingLookupInput{Kind: QuotePDFInfo, Key: testKey}))
	bin, raw, err := c.Operations.Result(ctx, testID)
	if err != nil || bin != nil || string(raw) != "{}" {
		t.Fatalf("operation JSON: %v", err)
	}
	ok(c.Images.Upload(ctx, file, nil))
	ok(c.Images.Get(ctx, testID))
	ok(c.Images.Delete(ctx, testID))
	ok(c.Transforms.Get(ctx, testID))
	ok(c.Transforms.Delete(ctx, testID))
	ok(c.Outputs.SummaryWithScope(ctx, "generated"))
	ok(c.Artifacts.Get(ctx, testID))
	ok(c.Artifacts.Delete(ctx, testID))
	ok(c.Artifacts.Save(ctx, file, ArtifactSaveInput{Kind: ArtifactPDFProtect, ContentType: "application/pdf", DisplayName: "Protected.pdf", Password: testKey}))
	if !reflect.DeepEqual(h.files["file"], []string{string(file)}) {
		t.Fatal("artifact upload must contain exactly one copy of the source file")
	}
	if h.fields["password"] != testKey || h.fields["requestSnapshot"] != "" {
		t.Fatal("artifact password handling")
	}
	ok(c.DynamicCodes.Capabilities(ctx))
	ok(c.DynamicCodes.Get(ctx, testID))
	ok(c.DynamicCodes.Create(ctx, DynamicCreateInput{Name: "Docs", Destination: testSite}, testKey))
	dest := "https://imazeo.com/docs/"
	ok(c.DynamicCodes.Update(ctx, testID, DynamicEditInput{ExpectedRevision: 1, Destination: &dest}, "34a10fd6-31e8-4ff0-a13a-6ad91f17e244"))
	ok(c.DynamicCodes.Analytics(ctx, testID, nil))
	ok(c.Conversions.Capabilities(ctx))
	ok(c.Conversions.Get(ctx, testID))
	ok(c.Conversions.Lookup(ctx, testKey))
	ok(c.Conversions.Save(ctx, testID))
	ok(c.Conversions.Cancel(ctx, testID))
	h.checkProcessing = true
	ok(c.Conversions.DOCX(ctx, file, p, nil))
	ok(c.Conversions.XLSX(ctx, file, p, nil))
	ok(c.Conversions.PPTX(ctx, file, p, nil))
	ok(c.Conversions.Website(ctx, testSite, p, nil))
	h.checkProcessing = false
	h.data = "[]"
	ok(c.Images.List(ctx, PageParams{}))
	ok(c.Transforms.List(ctx, PageParams{}))
	ok(c.Outputs.List(ctx, nil))
	ok(c.DynamicCodes.List(ctx, nil))
	ok(c.Artifacts.List(ctx, nil))
	ok(c.Conversions.List(ctx, "website"))
	h.data = ""
	ok(c.Images.Download(ctx, testID))
	ok(c.Transforms.Download(ctx, testID, nil))
	ok(c.Artifacts.Download(ctx, testID))
	ok(c.DynamicCodes.ExportAnalytics(ctx, testID, nil))
	ok(c.Conversions.Download(ctx, testID))
	bin, raw, err = c.Operations.Result(ctx, testID)
	if err != nil || bin == nil || raw != nil {
		t.Fatalf("operation binary: %v", err)
	}
	h.checkProcessing = true
	width := 800
	ok(c.Transforms.Create(ctx, TransformRequest{ImageID: testID, Transform: &TransformSpec{Width: &width}}, p))
	ok(c.QR.Generate(ctx, QRGenerateInput{Content: testSite}, p))
	ok(c.Barcodes.Generate(ctx, BarcodeGenerateInput{Type: "code128", Content: "IMZ-128"}, p))
	ok(c.Conversions.CaptureHTML(ctx, HTMLCaptureInput{HTML: "<h1>Inventory</h1>", Format: "png"}, p))
	h.checkProcessing = false
	checkPDF(t, ctx, c.PDF, h, p)
	for path, methods := range h.spec.Paths {
		for method := range methods {
			if !h.seen[method+" "+path] {
				t.Errorf("uncovered %s %s", method, path)
			}
		}
	}
	t.Logf("checked %d project operations", len(h.seen))
}

func checkPDF(t *testing.T, ctx context.Context, pdf *PDFResource, h *contractTransport, p ProcessingOptions) {
	file := []byte("first")
	ok := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	h.data = `{"title":"Report","signed":true}`
	metadata, err := pdf.MetadataSource(ctx, file)
	if err != nil || !metadata.Signed {
		t.Fatalf("metadata: %v", err)
	}
	h.data = `{"fields":[{"name":"active","type":"checkbox","editable":true,"value":false}]}`
	form, err := pdf.FormFieldsSource(ctx, file)
	if err != nil || len(form.Fields) != 1 || form.Fields[0].Value != false {
		t.Fatalf("form fields: %v", err)
	}
	h.data = `{"maxPages":2,"thumbnails":["QQ==",null]}`
	thumbs, err := pdf.Thumbnails(ctx, file)
	if err != nil || len(thumbs.Thumbnails) != 2 || string(thumbs.Thumbnails[0]) != "A" || thumbs.Thumbnails[1] != nil {
		t.Fatalf("thumbnails: %v", err)
	}
	h.data = `{"pageCount":2,"pageNumber":2,"png":"QQ=="}`
	ok(pdf.CropSource(ctx, file, 2))
	source, err := pdf.RedactSource(ctx, file, 2)
	if err != nil || string(source.PNG) != "A" || source.PageNumber != 2 {
		t.Fatalf("page: %v", err)
	}
	h.checkProcessing = true
	h.data = `{"pageCount":1,"pages":[{"rotation":90}],"details":{"tagged":true}}`
	info, err := pdf.Info(ctx, file, nil, p)
	if err != nil || info.Details == nil || !info.Details.Tagged || len(info.Pages) != 1 || *info.Pages[0].Rotation != 90 {
		t.Fatalf("inspection: %v", err)
	}
	h.data = `{"images":[{"page":1,"width":24,"height":24,"png":"QQ=="}]}`
	images, err := pdf.Images(ctx, file, "1", p)
	if err != nil || len(images.Images) != 1 || string(images.Images[0].PNG) != "A" {
		t.Fatalf("images: %v", err)
	}
	h.data = `{"parts":[{"start":1,"end":2,"pdf":"Qg=="}]}`
	split, err := pdf.Split(ctx, file, "1-2", p)
	if err != nil || len(split.Parts) != 1 || string(split.Parts[0].PDF) != "B" || h.query["splitMode"][0] != "ranges" {
		t.Fatalf("parts: %v", err)
	}
	ok(pdf.Split(ctx, file, "", p))
	if h.query["splitMode"][0] != "pages" || h.query["ranges"] != nil {
		t.Fatal("unexpected split selection")
	}
	h.data = ""
	ok(pdf.Render(ctx, file, &PDFRenderOptions{Pages: "1"}, p))
	ok(pdf.Extract(ctx, file, PDFExtractOptions{Pages: "1"}, p))
	files := [][]byte{file, []byte("second")}
	ok(pdf.Merge(ctx, files, p))
	ok(pdf.Organize(ctx, files, []PDFPageEdit{{Page: 3}, {Source: 2, Page: 1, Rotation: 90}}, p))
	if h.query["layout"][0] != "3:0,2/1:90" || !reflect.DeepEqual(h.files["file"], []string{"first", "second"}) {
		t.Fatal("organize order or layout")
	}
	ok(pdf.Text(ctx, file, "1", p))
	ok(pdf.Compress(ctx, file, "balanced", p))
	ok(pdf.Protect(ctx, file, testKey, p))
	if h.fields["password"] != testKey {
		t.Fatal("password field missing")
	}
	ok(pdf.Unlock(ctx, file, testKey, p))
	clear := ""
	ok(pdf.Metadata(ctx, file, PDFMetadata{Title: &clear}, false, p))
	if !reflect.DeepEqual(h.fields, map[string]string{"title": ""}) {
		t.Fatal("empty and omitted metadata must differ")
	}
	ok(pdf.FormFields(ctx, file, []PDFFormChange{{Name: "Plan", Value: nil}, {Name: "Active", Value: false}}, false, p))
	if h.fields["values"] != `[{"name":"Plan","value":null},{"name":"Active","value":false}]` {
		t.Fatal("form changes lost null or false")
	}
	ok(pdf.OCR(ctx, file, PDFOCROptions{Language: "eng", RecognitionQuality: "high"}, p))
	ok(pdf.PDFA(ctx, file, 2, false, p))
	ok(pdf.Flatten(ctx, file, "forms", false, p))
	ok(pdf.Repair(ctx, file, false, p))
	ok(pdf.Watermark(ctx, file, PDFWatermarkOptions{Text: "Issued", Opacity: 50}, p))
	if h.fields["text"] != "Issued" || h.query["type"][0] != "text" {
		t.Fatal("text watermark")
	}
	ok(pdf.Watermark(ctx, file, PDFWatermarkOptions{Image: []byte("logo")}, p))
	if h.files["image"][0] != "logo" || h.query["type"][0] != "image" {
		t.Fatal("image watermark")
	}
	ok(pdf.Crop(ctx, file, PDFBox{Left: 10, Top: 20, Right: 900, Bottom: 950}, "1", false, p))
	if h.query["cropBox"][0] != "10,20,900,950" {
		t.Fatal("crop box encoding")
	}
	ok(pdf.Redact(ctx, file, []PDFRedactionBox{{Page: 1, Left: 10, Top: 20, Right: 900, Bottom: 950}}, false, p))
	if h.fields["boxes"] != `[{"page":1,"left":10,"top":20,"right":900,"bottom":950}]` {
		t.Fatal("redaction box encoding")
	}
	binary, err := pdf.Resize(ctx, file, PDFResizeOptions{PageSize: "custom", WidthMM: 150.5, HeightMM: 200}, p)
	if err != nil || string(binary.PDF) != "binary" || binary.RequestID != "req-header" || binary.FirstPage != nil {
		t.Fatalf("PDF binary: %v", err)
	}
	h.data = `{"pdf":"QQ==","firstPage":"Qg==","pageCount":3,"previewPageNumber":2}`
	preview, err := pdf.PageNumbers(ctx, file, PDFPageNumbersOptions{Preview: true, Ranges: "2-3"}, p)
	if err != nil || string(preview.PDF) != "A" || string(preview.FirstPage) != "B" || preview.RequestID != "req-json" || *preview.PreviewPageNumber != 2 || h.query["preview"][0] != "true" {
		t.Fatalf("PDF preview: %v", err)
	}
	layout := PDFLayout{Preview: true, Password: testKey, PaperSize: "Letter"}
	render := false
	ok(pdf.DOCXToPDF(ctx, file, &DOCXPDFOptions{RenderHeaders: &render}, &layout, p))
	if h.query["renderHeaders"][0] != "false" {
		t.Fatal("false source option lost")
	}
	size := "A4"
	ok(pdf.XLSXToPDF(ctx, file, &XLSXPDFOptions{PaperSize: &size}, &layout, p))
	var decoded PDFLayout
	if json.Unmarshal([]byte(h.fields["pdf"]), &decoded) != nil || decoded != layout || h.query["paperSize"][0] != size {
		t.Fatal("source and output settings mixed")
	}
	ok(pdf.PPTXToPDF(ctx, file, nil, &layout, p))
	ok(pdf.HTMLToPDF(ctx, HTMLPDFInput{PDFLayout: layout, HTML: "<h1>Inventory</h1>"}, p))
	if h.fields["preview"] != "true" || h.fields["password"] != `"`+testKey+`"` {
		t.Fatal("HTML layout")
	}
	ok(pdf.WebsiteToPDF(ctx, WebsitePDFInput{PDFLayout: layout, URL: testSite, Capture: &PDFCaptureSelection{Mode: "viewport"}}, p))
	if h.fields["capture"] != `{"mode":"viewport"}` {
		t.Fatal("capture selection")
	}
	ok(pdf.ImageToPDF(ctx, ImagePDFInput{PDFLayout: layout, ImageID: testID}, p))
}
