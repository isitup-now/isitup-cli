// Package api is a thin client for isitup.now's public JSON API
// (GET /api/v1/check). It has no third-party dependencies on purpose —
// this binary gets installed via curl|sh, and a smaller dependency
// tree is a smaller thing to audit and trust.
package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"
)

// Result mirrors one entry in the /api/v1/check response body.
//
// The JSON tags here are a contract with the server
// (IsitupNowWeb.Api.V1.CheckController) — don't rename or remove a
// field without checking that side too. New fields are safe to add on
// either end; existing consumers just won't see them.
type Result struct {
	Domain         string `json:"domain"`
	Status         string `json:"status"` // "up", "down", or "error"
	StatusCode     *int   `json:"status_code"`
	ResponseTimeMs *int   `json:"response_time_ms"`
	Scheme         string `json:"scheme"`
	Reason         string `json:"reason"`
	CheckedAt      string `json:"checked_at"`
}

type checkResponse struct {
	Results []Result `json:"results"`
}

type errorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// Client talks to one instance of the isitup.now API.
type Client struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// NewClient builds a Client. version is embedded in the User-Agent
// header (e.g. "isitup-cli/1.2.0 (darwin/arm64)") so the server can
// tell CLI traffic apart from browser traffic in its logs and rate
// limits — see the api_v1 rate-limit tier on the server side, which is
// deliberately more generous than the browser-facing one.
func NewClient(baseURL string, timeout time.Duration, version string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
		userAgent: fmt.Sprintf("isitup-cli/%s (%s/%s)", version, runtime.GOOS, runtime.GOARCH),
	}
}

// Check asks the API for the status of one or more domains and
// returns one Result per domain, in no particular guaranteed order
// (checks run concurrently server-side). A non-nil error here means
// the request itself failed — rate limited, network error, bad
// request — not that a domain was down. A domain being down is a
// perfectly normal Result with Status == "down", not a Go error.
func (c *Client) Check(domains []string) ([]Result, error) {
	if len(domains) == 0 {
		return nil, fmt.Errorf("no domains given")
	}

	// One comma-separated "domain" param, not repeated "?domain=a&domain=b".
	// Elixir/Plug's default query-string parser treats plain repeated
	// keys as "last value wins" (only bracket-style "domain[]=a&domain[]=b"
	// accumulates into a list) — sending them repeated silently dropped
	// every domain but the last one. Comma-joining avoids depending on
	// that framework-specific parsing quirk entirely.
	q := url.Values{}
	q.Set("domain", strings.Join(domains, ","))

	endpoint := c.baseURL + "/api/v1/check?" + q.Encode()

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not reach %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var out checkResponse
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return nil, fmt.Errorf("decoding response: %w", err)
		}
		return out.Results, nil

	case http.StatusTooManyRequests:
		return nil, fmt.Errorf("%s", apiMessage(resp, "rate limited — try again shortly"))

	case http.StatusBadRequest:
		return nil, fmt.Errorf("%s", apiMessage(resp, "bad request"))

	default:
		return nil, fmt.Errorf("unexpected response from %s: %s", c.baseURL, resp.Status)
	}
}

// apiMessage tries to pull a human-readable message out of a JSON
// error body ({"error": "...", "message": "..."}), falling back to a
// generic message if the body isn't in that shape — the API should
// always return this shape, but a CLI talking to an unknown or future
// server version shouldn't crash if it doesn't.
func apiMessage(resp *http.Response, fallback string) string {
	var e errorResponse
	if json.NewDecoder(resp.Body).Decode(&e) == nil && e.Message != "" {
		return e.Message
	}
	return fallback
}
