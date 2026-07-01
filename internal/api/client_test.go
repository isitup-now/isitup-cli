package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClient_Check_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Must be ONE comma-joined "domain" param, not two repeated
		// "?domain=" params — this is the exact bug that dropped a
		// domain in production. Regression-tested here on purpose.
		got := r.URL.Query()["domain"]
		if len(got) != 1 {
			t.Fatalf("expected exactly one \"domain\" query param, got %d: %v", len(got), got)
		}
		if got[0] != "example.com,example.org" {
			t.Errorf("domain param = %q, want %q", got[0], "example.com,example.org")
		}
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "isitup-cli/") {
			t.Errorf("User-Agent = %q, want isitup-cli/... prefix", ua)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(checkResponse{
			Results: []Result{
				{Domain: "example.com", Status: "up"},
				{Domain: "example.org", Status: "down", Reason: "timeout"},
			},
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second, "test")
	results, err := client.Check([]string{"example.com", "example.org"})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Status != "up" || results[1].Status != "down" {
		t.Errorf("unexpected statuses: %+v", results)
	}
}

func TestClient_Check_RateLimited(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(errorResponse{
			Error:   "rate_limited",
			Message: "Too many requests. Try again in 12s.",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, 5*time.Second, "test")
	_, err := client.Check([]string{"example.com"})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "Try again in 12s") {
		t.Errorf("error = %q, want it to surface the server's message", err.Error())
	}
}

func TestClient_Check_NoDomains(t *testing.T) {
	client := NewClient("http://example.invalid", 5*time.Second, "test")
	_, err := client.Check(nil)
	if err == nil {
		t.Fatal("expected an error for zero domains, got nil")
	}
}

func TestClient_Check_Unreachable(t *testing.T) {
	// A closed server: connections to this address will be refused.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	client := NewClient(url, 1*time.Second, "test")
	_, err := client.Check([]string{"example.com"})
	if err == nil {
		t.Fatal("expected an error for an unreachable server, got nil")
	}
}
