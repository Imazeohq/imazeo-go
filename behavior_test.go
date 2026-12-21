package imazeo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentDiscoveryRespectsCancellation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/v1/api-key/context" {
			if count.Add(1) == 1 {
				close(started)
			}
			<-release
			w.Write([]byte(`{"success":true,"data":{"projectId":"project"}}`))
			return
		}
		if req.URL.Path != "/v1/projects/project/images" {
			t.Errorf("wrong path %s", req.URL.Path)
		}
		w.Write([]byte(`{"success":true,"data":[]}`))
	}))
	defer server.Close()
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	c, err := New(WithBaseURL(server.URL), WithAPIKey("sdk-test"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := make(chan error, 12)
	for i := 0; i < cap(results); i++ {
		go func() { _, err := c.Images.List(ctx, PageParams{}); results <- err }()
	}
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("discovery did not start")
	}
	waiting, stop := context.WithCancel(ctx)
	stop()
	if _, err := c.Images.List(waiting, PageParams{}); !errors.Is(err, context.Canceled) {
		t.Errorf("waiting caller: %v", err)
	}
	unblock()
	for i := 0; i < cap(results); i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if count.Load() != 1 {
		t.Errorf("context lookup count %d", count.Load())
	}
}

func TestInvalidInputsNeverSend(t *testing.T) {
	h := &contractTransport{t: t}
	c, err := New(WithAPIKey("sdk-test"), WithProjectID(testProject), WithHTTPClient(&http.Client{Transport: h}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	data := []byte("file")
	invalid := func(_ any, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("expected rejection")
		}
	}
	invalid(c.PDF.ImageToPDF(ctx, ImagePDFInput{URL: testSite, ImageID: testID}))
	invalid(c.PDF.ImageToPDF(ctx, ImagePDFInput{ImageID: testID, Transform: &TransformSpec{Format: "png"}}))
	invalid(c.PDF.Resize(ctx, data, PDFResizeOptions{PageSize: "custom"}))
	invalid(c.PDF.Watermark(ctx, data, PDFWatermarkOptions{Text: "stamp", Image: data}))
	invalid(c.PDF.Organize(ctx, [][]byte{data}, []PDFPageEdit{{Page: 1, Rotation: 45}}))
	invalid(c.Artifacts.Save(ctx, data, ArtifactSaveInput{Kind: ArtifactPDFProtect}))
	invalid(c.Artifacts.Save(ctx, data, ArtifactSaveInput{Kind: ArtifactQR, Password: testKey}))
	invalid(c.Conversions.Website(ctx, testSite, ProcessingOptions{}, nil))
	invalid(c.Images.Upload(ctx, data, &UploadOptions{Filename: "file\r\nX-Test: invalid"}))
	invalid(c.Images.Get(ctx, ".."))
}

func TestMalformedPreviewRetainsRequestID(t *testing.T) {
	for _, payload := range []string{`{"pdf":"?"}`, `{"firstPage":null}`} {
		h := &contractTransport{t: t, spec: contract(t), seen: map[string]bool{}, data: payload}
		c, err := New(WithAPIKey("sdk-test"), WithProjectID(testProject), WithHTTPClient(&http.Client{Transport: h}))
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.PDF.Repair(context.Background(), []byte("file"), true)
		var network *NetworkError
		var api *Error
		if !errors.As(err, &network) || !errors.As(err, &api) || api.RequestID != "req-json" {
			t.Fatalf("unexpected preview error: %v", err)
		}
	}
}

func TestMultiPageRenderPreservesBase64(t *testing.T) {
	h := &contractTransport{t: t, spec: contract(t), seen: map[string]bool{}, data: `{"pages":[{"pageNumber":1,"data":"QQ=="},{"pageNumber":2,"data":"Qg=="}]}`}
	c, err := New(WithAPIKey("sdk-test"), WithProjectID(testProject), WithHTTPClient(&http.Client{Transport: h}))
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.PDF.Render(context.Background(), []byte("file"), &PDFRenderOptions{Pages: "1,2"})
	if err != nil || out.Binary != nil || len(out.Pages) != 2 || out.Pages[1].Data != "Qg==" || out.RequestID != "req-json" {
		t.Fatalf("unexpected result %#v, %v", out, err)
	}
}
