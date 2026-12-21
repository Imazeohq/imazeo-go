package imazeo

// PDFInspectionDetails — Additional document properties returned by Info.
type PDFInspectionDetails struct {
	Title      string  `json:"title"`
	Author     string  `json:"author"`
	Subject    string  `json:"subject"`
	Keywords   string  `json:"keywords"`
	Signed     bool    `json:"signed"`
	FileBytes  int64   `json:"fileBytes"`
	Version    string  `json:"version"`
	Creator    string  `json:"creator"`
	Producer   string  `json:"producer"`
	CreatedAt  *string `json:"createdAt"`
	ModifiedAt *string `json:"modifiedAt"`
	FormType   string  `json:"formType"`
	Tagged     bool    `json:"tagged"`
	Linearized bool    `json:"linearized"`
	Portfolio  bool    `json:"portfolio"`
}

// PDFMetadataSource — Current editable document properties and security flags.
type PDFMetadataSource struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Subject   string `json:"subject"`
	Keywords  string `json:"keywords"`
	Signed    bool   `json:"signed"`
	Encrypted bool   `json:"encrypted"`
}

// PDFFormSource — Available form controls and document flags.
type PDFFormSource struct {
	Fields []PDFFormField `json:"fields"`
	Signed bool           `json:"signed"`
	XFA    bool           `json:"xfa"`
}

// PDFFormField — Use Editable and Options before sending changes.
type PDFFormField struct {
	Name      string          `json:"name"`
	Type      string          `json:"type"`
	Value     any             `json:"value"`
	Editable  bool            `json:"editable"`
	Label     string          `json:"label"`
	Reason    string          `json:"reason"`
	Multiline *bool           `json:"multiline"`
	MaxLength *int            `json:"maxLength"`
	Multiple  *bool           `json:"multiple"`
	Options   []PDFFormOption `json:"options"`
}

// PDFFormOption — An export value and its display label.
type PDFFormOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// PDFFormChange — Value accepts a string, bool, []string or nil to clear a single choice.
type PDFFormChange struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

// PDFPageSource — A page rendered as PNG for cropping or redaction.
type PDFPageSource struct {
	PageNumber int    `json:"pageNumber"`
	PageCount  int    `json:"pageCount"`
	PNG        []byte `json:"png"`
}

// PDFThumbnails — Page images in order. Unavailable thumbnails are nil.
type PDFThumbnails struct {
	MaxPages   int      `json:"maxPages"`
	Thumbnails [][]byte `json:"thumbnails"`
}

// PDFImages — Embedded images extracted from the selected pages.
type PDFImages struct {
	Images []PDFExtractedImage `json:"images"`
}

// PDFExtractedImage — A decoded PNG with its page and dimensions.
type PDFExtractedImage struct {
	Page   int    `json:"page"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	PNG    []byte `json:"png"`
}

// PDFSplit — Individual PDFs produced by splitting a document.
type PDFSplit struct {
	Parts []PDFPart `json:"parts"`
}

// PDFPart — A decoded PDF and its inclusive page interval.
type PDFPart struct {
	Start int    `json:"start"`
	End   int    `json:"end"`
	PDF   []byte `json:"pdf"`
}

// PDFDocumentResult — PDF holds the complete file in both modes. FirstPage contains optional PNG bytes.
type PDFDocumentResult struct {
	PDF               []byte `json:"pdf"`
	FirstPage         []byte `json:"firstPage"`
	PageCount         int    `json:"pageCount"`
	PreviewPageNumber *int   `json:"previewPageNumber"`
	RequestID         string `json:"-"`
}

// PDFRedactionBox — Coordinates use thousandths of the displayed page from the upper left.
type PDFRedactionBox struct {
	Page   int `json:"page"`
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// PDFMetadata — Nil preserves an existing field. A pointer to an empty string clears it.
type PDFMetadata struct {
	Title    *string `json:"title,omitempty"`
	Author   *string `json:"author,omitempty"`
	Subject  *string `json:"subject,omitempty"`
	Keywords *string `json:"keywords,omitempty"`
}

// PDFOCROptions — Use eng, spa or fra and standard or high recognition quality.
type PDFOCROptions struct {
	Language           string `json:"language,omitempty"`
	RecognitionQuality string `json:"recognitionQuality,omitempty"`
	Ranges             string `json:"ranges,omitempty"`
	Preview            bool   `json:"preview,omitempty"`
}

// PDFPageNumbersOptions — NumberFormat accepts number, page or page-of-total.
type PDFPageNumbersOptions struct {
	Position     string `json:"position,omitempty"`
	NumberFormat string `json:"numberFormat,omitempty"`
	StartNumber  int    `json:"startNumber,omitempty"`
	Font         string `json:"font,omitempty"`
	FontSize     int    `json:"fontSize,omitempty"`
	Color        string `json:"color,omitempty"`
	Ranges       string `json:"ranges,omitempty"`
	Preview      bool   `json:"preview,omitempty"`
}

// PDFResizeOptions — Choose A4, Letter or custom with WidthMM and HeightMM.
type PDFResizeOptions struct {
	PageSize    string  `json:"pageSize,omitempty"`
	Orientation string  `json:"orientation,omitempty"`
	WidthMM     float64 `json:"widthMm,omitempty"`
	HeightMM    float64 `json:"heightMm,omitempty"`
	Scaling     string  `json:"scaling,omitempty"`
	Ranges      string  `json:"ranges,omitempty"`
	Preview     bool    `json:"preview,omitempty"`
}

// PDFLayout — Output paper, margins in millimeters, optional password and preview.
type PDFLayout struct {
	PaperSize    string   `json:"paperSize,omitempty"`
	Orientation  string   `json:"orientation,omitempty"`
	MarginTop    *float64 `json:"marginTop,omitempty"`
	MarginRight  *float64 `json:"marginRight,omitempty"`
	MarginBottom *float64 `json:"marginBottom,omitempty"`
	MarginLeft   *float64 `json:"marginLeft,omitempty"`
	Password     string   `json:"password,omitempty"`
	Preview      bool     `json:"preview,omitempty"`
}

// PDFCaptureSelection — Viewport, full page, element or clip options for web PDFs.
type PDFCaptureSelection struct {
	Scale             float64 `json:"scale,omitempty"`
	Mode              string  `json:"mode,omitempty"`
	Width             int     `json:"width,omitempty"`
	Height            int     `json:"height,omitempty"`
	Selector          string  `json:"selector,omitempty"`
	ClipX             *int    `json:"clipX,omitempty"`
	ClipY             *int    `json:"clipY,omitempty"`
	ClipWidth         int     `json:"clipWidth,omitempty"`
	ClipHeight        int     `json:"clipHeight,omitempty"`
	JavaScriptEnabled *bool   `json:"javascriptEnabled,omitempty"`
	BlockTrackers     *bool   `json:"blockTrackers,omitempty"`
	AutoScroll        *bool   `json:"autoScroll,omitempty"`
	FreezeAnimations  *bool   `json:"freezeAnimations,omitempty"`
	OmitBackground    *bool   `json:"omitBackground,omitempty"`
	ColorScheme       string  `json:"colorScheme,omitempty"`
	ReducedMotion     *bool   `json:"reducedMotion,omitempty"`
	WaitUntil         string  `json:"waitUntil,omitempty"`
	WaitMS            *int    `json:"waitMs,omitempty"`
}

// HTMLCaptureInput — HTML and optional CSS to render directly to an image.
type HTMLCaptureInput struct {
	HTML             string  `json:"html,omitempty"`
	CSS              string  `json:"css,omitempty"`
	Scale            float64 `json:"scale,omitempty"`
	Format           string  `json:"format,omitempty"`
	Quality          int     `json:"quality,omitempty"`
	Mode             string  `json:"mode,omitempty"`
	Width            int     `json:"width,omitempty"`
	Height           int     `json:"height,omitempty"`
	Selector         string  `json:"selector,omitempty"`
	ClipX            *int    `json:"clipX,omitempty"`
	ClipY            *int    `json:"clipY,omitempty"`
	ClipWidth        int     `json:"clipWidth,omitempty"`
	ClipHeight       int     `json:"clipHeight,omitempty"`
	FreezeAnimations *bool   `json:"freezeAnimations,omitempty"`
	OmitBackground   *bool   `json:"omitBackground,omitempty"`
	ColorScheme      string  `json:"colorScheme,omitempty"`
	ReducedMotion    *bool   `json:"reducedMotion,omitempty"`
}

// HTMLPDFInput — Embedded HTML and CSS for a PDF.
type HTMLPDFInput struct {
	PDFLayout
	HTML            string               `json:"html,omitempty"`
	CSS             string               `json:"css,omitempty"`
	Scale           float64              `json:"scale,omitempty"`
	CSSMedia        string               `json:"cssMedia,omitempty"`
	PrintBackground *bool                `json:"printBackground,omitempty"`
	Capture         *PDFCaptureSelection `json:"capture,omitempty"`
}

// WebsitePDFInput — Public website and browser settings for a PDF.
type WebsitePDFInput struct {
	PDFLayout
	URL               string               `json:"url,omitempty"`
	Device            string               `json:"device,omitempty"`
	ColorScheme       string               `json:"colorScheme,omitempty"`
	JavaScriptEnabled *bool                `json:"javascriptEnabled,omitempty"`
	Scale             float64              `json:"scale,omitempty"`
	CSSMedia          string               `json:"cssMedia,omitempty"`
	PrintBackground   *bool                `json:"printBackground,omitempty"`
	Capture           *PDFCaptureSelection `json:"capture,omitempty"`
}

// ImagePDFInput — Set exactly one of ImageID and URL. Omit image format and quality.
type ImagePDFInput struct {
	PDFLayout
	ImageID        string         `json:"imageId,omitempty"`
	URL            string         `json:"url,omitempty"`
	MaxOutputBytes int64          `json:"maxOutputBytes,omitempty"`
	Transform      *TransformSpec `json:"transform,omitempty"`
}

// PDFPageEdit selects a one-based page. Source defaults to the first file.
type PDFPageEdit struct{ Page, Rotation, Source int }

// PDFBox contains edges in thousandths of the displayed page from the upper left.
type PDFBox struct{ Left, Top, Right, Bottom int }

// PDFWatermarkOptions takes either text or an image. Opacity is a percentage.
type PDFWatermarkOptions struct {
	Text             string
	Image            []byte
	ImageOptions     *UploadOptions
	Position, Ranges string
	Opacity          int
	Rotation         *int
	Size             int
	Font             string
	FontSize         int
	Color            string
	Preview          bool
}

// DOCXPDFOptions controls the source rendering before PDF layout.
type DOCXPDFOptions struct {
	Page                      *int     `json:"page,omitempty"`
	Scale                     *float64 `json:"scale,omitempty"`
	FitSinglePage             *bool    `json:"fitSinglePage,omitempty"`
	HonorWordPageBreaks       *bool    `json:"honorWordPageBreaks,omitempty"`
	RenderHeaders             *bool    `json:"renderHeaders,omitempty"`
	RenderFooters             *bool    `json:"renderFooters,omitempty"`
	RenderFootnotes           *bool    `json:"renderFootnotes,omitempty"`
	RenderEndnotes            *bool    `json:"renderEndnotes,omitempty"`
	RepairBrokenRelationships *bool    `json:"repairBrokenRelationships,omitempty"`
	UnwrapSdt                 *bool    `json:"unwrapSdt,omitempty"`
	CollapseMcAlternate       *bool    `json:"collapseMcAlternate,omitempty"`
	IgnoreImageWrap           *bool    `json:"ignoreImageWrap,omitempty"`
	IgnoreTableWrap           *bool    `json:"ignoreTableWrap,omitempty"`
	ApplyWordChrome           *bool    `json:"applyWordChrome,omitempty"`
	NormalizeTheme            *bool    `json:"normalizeTheme,omitempty"`
	RenderChanges             *bool    `json:"renderChanges,omitempty"`
}

// XLSXPDFOptions controls the source rendering before PDF layout.
type XLSXPDFOptions struct {
	Page          *int     `json:"page,omitempty"`
	Scale         *float64 `json:"scale,omitempty"`
	Engine        *string  `json:"engine,omitempty"`
	Sheet         *int     `json:"sheet,omitempty"`
	RenderMode    *string  `json:"renderMode,omitempty"`
	Range         *string  `json:"range,omitempty"`
	ShowGridLines *bool    `json:"showGridLines,omitempty"`
	PaperSize     *string  `json:"paperSize,omitempty"`
}

// PPTXPDFOptions controls the source rendering before PDF layout.
type PPTXPDFOptions struct {
	Page   *int     `json:"page,omitempty"`
	Scale  *float64 `json:"scale,omitempty"`
	Engine *string  `json:"engine,omitempty"`
}
