// Command isitup checks website status from the terminal, backed by
// isitup.now's public API.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/isitup-now/isitup-cli/internal/api"
	"github.com/isitup-now/isitup-cli/internal/output"
)

// version is overridden at build time via -ldflags "-X main.version=...",
// see .goreleaser.yml. Left as "dev" for local `go build`/`go run`.
var version = "dev"

const defaultAPIBase = "https://isitup.now"

// Exit codes are the actual interface for anyone scripting against
// this tool — see README "Exit codes" and /docs/cli on the site.
const (
	exitUp    = 0
	exitDown  = 1
	exitError = 2
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printUsage(os.Stderr)
		return exitError
	}

	switch args[0] {
	case "check":
		return runCheck(args[1:])
	case "version", "--version", "-v":
		fmt.Println("isitup version " + version)
		return exitUp
	case "help", "--help", "-h":
		printUsage(os.Stdout)
		return exitUp
	default:
		fmt.Fprintf(os.Stderr, "isitup: unknown command %q\n\n", args[0])
		printUsage(os.Stderr)
		return exitError
	}
}

func runCheck(args []string) int {
	// flag.Parse stops recognizing flags at the first non-flag
	// argument — so "isitup check example.com --json" would otherwise
	// silently treat "--json" as a second domain to check, not a
	// flag. That's the natural way most people type a command
	// (subject first, flags after), so reorder args before parsing
	// rather than forcing "isitup check --json example.com" as the
	// only working order.
	flagArgs, domains := reorderArgs(args, map[string]bool{"timeout": true, "api": true})

	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "machine-readable JSON output instead of human-readable text")
	quiet := fs.Bool("quiet", false, "no output at all — just the exit code")
	timeout := fs.Duration("timeout", 10*time.Second, "how long to wait for a response")
	apiBase := fs.String("api", defaultAPIBase, "override the API base URL")

	fs.Usage = func() {
		fmt.Fprint(os.Stderr, `Usage: isitup check <domain> [domain...] [flags]

Check one or more domains' live status.

Examples:
  isitup check example.com
  isitup check example.com github.com cloudflare.com
  isitup check example.com --json
  isitup check mysite.com --quiet || echo "mysite.com is down"

Flags:
`)
		fs.PrintDefaults()
	}

	if err := fs.Parse(flagArgs); err != nil {
		// flag already printed its own error + usage.
		return exitError
	}

	if len(domains) == 0 {
		fmt.Fprintln(os.Stderr, "isitup check: at least one domain is required")
		fs.Usage()
		return exitError
	}

	client := api.NewClient(*apiBase, *timeout, version)
	results, err := client.Check(domains)
	if err != nil {
		if !*quiet {
			fmt.Fprintf(os.Stderr, "isitup: %v\n", err)
		}
		return exitError
	}

	if !*quiet {
		if *jsonOut {
			if err := output.JSON(os.Stdout, results); err != nil {
				fmt.Fprintf(os.Stderr, "isitup: writing output: %v\n", err)
				return exitError
			}
		} else {
			output.Human(os.Stdout, results, output.UseColor(os.Stdout))
		}
	}

	return exitCodeFor(results)
}

// exitCodeFor decides the process exit code from a batch of results.
// "down" always wins over "error" regardless of which came first in
// the slice, since a real site being down is the more actionable
// signal for anything scripting against this — see README.
func exitCodeFor(results []api.Result) int {
	sawError := false

	for _, r := range results {
		switch r.Status {
		case "down":
			return exitDown
		case "error":
			sawError = true
		}
	}

	if sawError {
		return exitError
	}
	return exitUp
}

// reorderArgs splits args into flag tokens and positional (domain)
// tokens, regardless of how they were interleaved on the command
// line. flagsWithValue lists which flag names consume the following
// token as their value (e.g. "timeout" -> the "5s" after it); boolean
// flags like "json" and "quiet" don't consume anything extra. A flag
// already in "--name=value" form is left alone either way, since it's
// self-contained.
func reorderArgs(args []string, flagsWithValue map[string]bool) (flags []string, positional []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]

		if !strings.HasPrefix(a, "-") {
			positional = append(positional, a)
			continue
		}

		flags = append(flags, a)

		name := strings.TrimLeft(a, "-")
		hasInlineValue := strings.ContainsRune(name, '=')
		if !hasInlineValue && flagsWithValue[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return flags, positional
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `isitup — check website status from the command line

Usage:
  isitup check <domain> [domain...] [flags]
  isitup version
  isitup help

Run 'isitup check --help' for check-specific flags.

Docs: https://isitup.now/docs/cli
`)
}
