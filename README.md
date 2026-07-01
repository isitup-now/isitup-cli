# isitup

A free, open-source command-line tool for checking website status — macOS, Windows, and Linux. Backed by the same live checks as [isitup.now](https://isitup.now).

```
$ isitup check example.com github.com totallynotarealsite-xyz123.com
example.com                    UP     200 — 142ms
github.com                     UP     200 — 89ms
totallynotarealsite-xyz123.com DOWN   Could not resolve that domain
```

## Install

**macOS / Linux**

```sh
curl -fsSL https://isitup.now/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://isitup.now/install.ps1 | iex
```

Both scripts detect your OS/arch, pull the matching binary from [GitHub Releases](https://github.com/isitup-now/isitup-cli/releases), verify its checksum, and put it on your `PATH`.

Prefer to install manually? Grab a binary from the [releases page](https://github.com/isitup-now/isitup-cli/releases) directly, or build from source (see below).

## Usage

```sh
isitup check <domain> [domain...] [flags]
```

```sh
isitup check example.com
isitup check example.com github.com cloudflare.com
isitup check example.com --json
isitup check mysite.com --quiet || echo "mysite.com is down"
```

Flags can go before or after the domain list — `isitup check example.com --json` and `isitup check --json example.com` both work. (Go's stdlib `flag` package doesn't support that out of the box — see [Notes on the implementation](#notes-on-the-implementation) if you're curious why that needed fixing.)

### Flags

| Flag        | Description                                              |
| ----------- | ---------------------------------------------------------- |
| `--json`    | Machine-readable JSON output instead of colored text       |
| `--quiet`   | No output at all — just the exit code                      |
| `--timeout` | How long to wait for a response, e.g. `--timeout 5s`        |
| `--api`     | Override the API base URL (default `https://isitup.now`)   |

Color output is automatic when attached to a real terminal, and automatically disabled when piped to a file or another program — same convention as `ls`, `grep`, `git`. It also respects [`NO_COLOR`](https://no-color.org) if you've set that globally.

### Exit codes

This is the part that matters if you're scripting against it:

| Code | Meaning                                                              |
| ---- | --------------------------------------------------------------------- |
| `0`  | Every domain checked came back up                                     |
| `1`  | At least one domain checked came back down                            |
| `2`  | Something went wrong before a real check happened — bad domain, no network, rate limited |

```sh
isitup check mysite.com --quiet || send-alert "mysite.com is down"
```

`1` always wins over `2` in a mixed batch — if any domain is genuinely down, that's the more actionable signal, even if another domain in the same call errored out for an unrelated reason (see `internal logic in cmd/isitup/main.go:exitCodeFor`).

### JSON output

```sh
$ isitup check example.com --json
```

```json
{
  "results": [
    {
      "domain": "example.com",
      "status": "up",
      "status_code": 200,
      "response_time_ms": 142,
      "scheme": "https",
      "reason": null,
      "checked_at": "2026-07-01T12:00:00Z"
    }
  ]
}
```

Same shape the [public API](https://isitup.now/docs/cli) itself returns at `/api/v1/check` — the CLI is just a thin wrapper around it.

## Building from source

Requires Go 1.22+.

```sh
git clone https://github.com/isitup-now/isitup-cli
cd isitup-cli
make build
./bin/isitup check example.com
```

```sh
make test        # run the test suite
make lint         # vet + fmt-check + test
make build VERSION=v1.2.3   # embed a specific version string
```

No third-party dependencies — this is deliberate. A CLI installed via `curl | sh` is a trust-sensitive artifact; a smaller dependency tree is a smaller thing for anyone (including you) to audit before running it.

## Project layout

```
cmd/isitup/          entrypoint — flag parsing, command dispatch, exit codes
internal/api/         HTTP client for isitup.now's /api/v1/check endpoint
internal/output/      human-readable (colored) and JSON output formatting
install.sh            macOS/Linux installer
install.ps1           Windows installer
.goreleaser.yml        cross-compilation + GitHub Releases config
.github/workflows/     CI (test on every push) and release (on tag push) automation
```

## Notes on the implementation

A few decisions worth knowing about if you're reading the code:

- **Zero dependencies.** Everything here — HTTP client, JSON, ANSI color, terminal detection — is stdlib. No `cobra`, no `fatih/color`. Keeps the trust story simple and the binary small.
- **Flag reordering (`reorderArgs` in `main.go`).** Go's `flag.Parse` stops recognizing flags at the first non-flag argument. That means `isitup check example.com --json` would silently treat `--json` as a *second domain*, not a flag — which is exactly how most people naturally type a command (subject first, flags after). `reorderArgs` splits flags from positional args regardless of where they appear on the command line, before handing them to `flag.Parse`. Covered by `TestReorderArgs` in `main_test.go`, including the exact case that was originally broken.
- **The CLI doesn't rate-limit itself.** It's a thin HTTP client — nothing stops someone from bypassing it and hitting the API directly with `curl` in a loop, so the only rate limiting that matters is server-side, on `/api/v1/check` itself. The CLI does send a distinctive `User-Agent` (`isitup-cli/<version> (<os>/<arch>)`) so the server can (and does) give identified CLI/CI traffic a more generous limit tier than anonymous badge/browser traffic.
- **A domain being down is not a Go `error`.** `Client.Check` only returns an `error` for request-level failures (network error, rate limited, malformed request). A domain that's actually down is a perfectly normal `Result` with `Status: "down"` — that distinction is what makes the exit-code logic in `exitCodeFor` straightforward.

## License

[MIT](LICENSE)
