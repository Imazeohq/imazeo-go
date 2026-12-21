// Package imazeo provides a server-side client for the Imazeo v1 project API.
//
// See the [SDK documentation] for installation and examples.
//
// Create a client with New and WithAPIKey. Reuse it across goroutines for one
// project key. Each resource method takes a context for cancellation. The client
// resolves the project ID on demand unless WithProjectID supplies it.
//
// BinaryResult holds buffered bytes and response headers. PDFDocumentResult
// contains the generated PDF and, when requested and available, a PNG preview.
// Use errors.As with *Error or a specific type such as *RateLimitError.
//
// [SDK documentation]: https://imazeo.com/docs/sdks/
package imazeo
