package ocpi

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestEnsureMessageHeadersAddsUUIDs(t *testing.T) {
	req := &http.Request{Header: make(http.Header), URL: &url.URL{Path: "/ocpi/versions"}}
	if err := EnsureMessageHeaders(req); err != nil {
		t.Fatalf("EnsureMessageHeaders returned error: %v", err)
	}
	requestID := req.Header.Get(RequestIDHeader)
	correlationID := req.Header.Get(CorrelationIDHeader)
	if len(requestID) != 36 || len(correlationID) != 36 {
		t.Fatalf("expected UUID-shaped message IDs, got request=%q correlation=%q", requestID, correlationID)
	}
	if requestID == correlationID {
		t.Fatal("request ID and correlation ID should be independently generated")
	}
}

func TestEnsureMessageHeadersPreservesExistingValues(t *testing.T) {
	req := &http.Request{Header: make(http.Header), URL: &url.URL{Path: "/ocpi/versions"}}
	req.Header.Set(RequestIDHeader, "request-existing")
	if err := EnsureMessageHeaders(req); err != nil {
		t.Fatalf("EnsureMessageHeaders returned error: %v", err)
	}
	if got := req.Header.Get(RequestIDHeader); got != "request-existing" {
		t.Fatalf("request ID was overwritten: %q", got)
	}
	if got := req.Header.Get(CorrelationIDHeader); got == "" || strings.TrimSpace(got) != got {
		t.Fatalf("expected generated correlation ID, got %q", got)
	}
}

func TestEnsureMessageHeadersRejectsNilRequest(t *testing.T) {
	if err := EnsureMessageHeaders(nil); err == nil {
		t.Fatal("expected nil request to be rejected")
	}
}
