package hookbridge_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hookbridge/hookbridge-go/v3"
)

func TestDeleteEndpointReturnsServerReply(t *testing.T) {
	var gotMethod, gotPath string
	client := newMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"id":"ep_1","deleted":true},"meta":{"request_id":"req_1"}}`)
	})
	resp, err := client.DeleteEndpoint(context.Background(), "ep_1")
	if gotMethod != http.MethodDelete || gotPath != "/v1/endpoints/ep_1" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if err != nil || resp == nil || !resp.Deleted || resp.ID != "ep_1" {
		t.Fatalf("DeleteEndpoint: %#v %v", resp, err)
	}
}

func TestDeleteAPIKeyReturnsServerReply(t *testing.T) {
	var gotMethod, gotPath string
	client := newMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":{"deleted":true},"meta":{"request_id":"req_1"}}`)
	})
	resp, err := client.DeleteAPIKey(context.Background(), "key_1")
	if gotMethod != http.MethodDelete || gotPath != "/v1/api-keys/key_1" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if err != nil || resp == nil || !resp.Deleted {
		t.Fatalf("DeleteAPIKey: %#v %v", resp, err)
	}
}

func TestHealth(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotUA string
	client := newMockClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		gotAuth, gotUA = r.Header.Get("Authorization"), r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"healthy","service":"hookbridge-api-lambda","version":"dev","timestamp":"2026-12-19T21:31:35Z"}`)
	})
	resp, err := client.Health(context.Background())
	if gotMethod != http.MethodGet || gotPath != "/health" {
		t.Fatalf("unexpected request %s %s", gotMethod, gotPath)
	}
	if gotAuth != "" {
		t.Fatalf("Health must not send Authorization, got %q", gotAuth)
	}
	if gotUA == "" {
		t.Fatal("Health should still send User-Agent")
	}
	if err != nil || resp == nil {
		t.Fatalf("Health: %#v %v", resp, err)
	}
	if resp.Status != "healthy" || resp.Service != "hookbridge-api-lambda" || resp.Version != "dev" || resp.Timestamp.IsZero() {
		t.Fatalf("Health fields: %#v", resp)
	}
}

func TestHealthIgnoresTokenSource(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"healthy","service":"s","version":"v","timestamp":"2026-12-19T21:31:35Z"}`)
	}))
	t.Cleanup(srv.Close)
	failing := hookbridge.TokenSourceFunc(func(context.Context) (string, error) { return "", errors.New("no token") })
	client, err := hookbridge.NewClientWithTokenSource(failing, hookbridge.WithBaseURL(srv.URL), hookbridge.WithRetries(0))
	if err != nil {
		t.Fatalf("NewClientWithTokenSource: %v", err)
	}
	resp, err := client.Health(context.Background())
	if err != nil || resp == nil || resp.Status != "healthy" {
		t.Fatalf("Health with failing token source: %#v %v", resp, err)
	}
}

func TestHealthServerError(t *testing.T) {
	client := newMockClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":{"code":"UNAVAILABLE","message":"down"}}`)
	})
	resp, err := client.Health(context.Background())
	if err == nil || resp != nil {
		t.Fatalf("expected error, got %#v %v", resp, err)
	}
}
