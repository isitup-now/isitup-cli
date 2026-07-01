// Package output turns []api.Result into what actually gets printed —
// either colored, human-readable lines, or JSON for scripts.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/isitup-now/isitup-cli/internal/api"
)

const (
	colorReset = "\033[0m"
	colorBold  = "\033[1m"
	colorGreen = "\033[32m"
	colorRed   = "\033[31m"
	colorGray  = "\033[90m"
)

// UseColor decides whether ANSI color codes should be written to f.
// Color only makes sense for an actual terminal — piping into a file
// or another program should get plain text, same convention as ls,
// grep, git, etc. Also respects the NO_COLOR convention
// (https://no-color.org) so anyone who's set that globally gets it
// honored here too, without a separate flag.
func UseColor(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// Human writes one line per result. Column widths are fixed rather
// than computed from the longest domain in the batch — keeps output
// stable line-to-line instead of re-flowing based on what else is in
// the same request.
func Human(w io.Writer, results []api.Result, color bool) {
	for _, r := range results {
		fmt.Fprintln(w, formatLine(r, color))
	}
}

func formatLine(r api.Result, color bool) string {
	label, labelColor := statusLabel(r.Status)
	detail := formatDetail(r)

	if !color {
		return fmt.Sprintf("%-30s %-6s %s", r.Domain, label, detail)
	}

	return fmt.Sprintf(
		"%s%-30s%s %s%-6s%s %s%s%s",
		colorBold, r.Domain, colorReset,
		labelColor, label, colorReset,
		colorGray, detail, colorReset,
	)
}

func formatDetail(r api.Result) string {
	switch r.Status {
	case "up":
		ms := "?"
		if r.ResponseTimeMs != nil {
			ms = fmt.Sprintf("%dms", *r.ResponseTimeMs)
		}
		if r.StatusCode != nil {
			return fmt.Sprintf("%d — %s", *r.StatusCode, ms)
		}
		return ms
	default: // "down" or "error"
		return r.Reason
	}
}

func statusLabel(status string) (label string, color string) {
	switch status {
	case "up":
		return "UP", colorGreen
	case "down":
		return "DOWN", colorRed
	default:
		return "ERROR", colorRed
	}
}

// resultsEnvelope mirrors the server's {"results": [...]} response
// shape, so `isitup check --json` output is structurally identical to
// what /api/v1/check itself returns — one shape to parse whether you
// called the API directly or went through the CLI.
type resultsEnvelope struct {
	Results []api.Result `json:"results"`
}

// JSON writes results as {"results": [...]}, pretty-printed.
func JSON(w io.Writer, results []api.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(resultsEnvelope{Results: results})
}
