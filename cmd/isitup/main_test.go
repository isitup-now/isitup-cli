package main

import (
	"reflect"
	"testing"

	"github.com/isitup-now/isitup-cli/internal/api"
)

func TestReorderArgs(t *testing.T) {
	flagsWithValue := map[string]bool{"timeout": true, "api": true}

	tests := []struct {
		name           string
		args           []string
		wantFlags      []string
		wantPositional []string
	}{
		{
			name:           "flags before domains",
			args:           []string{"--api", "http://x", "example.com"},
			wantFlags:      []string{"--api", "http://x"},
			wantPositional: []string{"example.com"},
		},
		{
			name:           "domain first, flag after — the bug this exists to fix",
			args:           []string{"example.com", "--json"},
			wantFlags:      []string{"--json"},
			wantPositional: []string{"example.com"},
		},
		{
			name:           "multiple domains with flags interleaved on both sides",
			args:           []string{"--api", "http://x", "example.com", "--json", "github.com"},
			wantFlags:      []string{"--api", "http://x", "--json"},
			wantPositional: []string{"example.com", "github.com"},
		},
		{
			name:           "boolean flag does not consume the next token",
			args:           []string{"--quiet", "example.com"},
			wantFlags:      []string{"--quiet"},
			wantPositional: []string{"example.com"},
		},
		{
			name:           "inline --flag=value form is left as one token, nothing extra consumed",
			args:           []string{"example.com", "--timeout=5s"},
			wantFlags:      []string{"--timeout=5s"},
			wantPositional: []string{"example.com"},
		},
		{
			name:           "no args",
			args:           []string{},
			wantFlags:      nil,
			wantPositional: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFlags, gotPositional := reorderArgs(tt.args, flagsWithValue)
			if !reflect.DeepEqual(gotFlags, tt.wantFlags) {
				t.Errorf("flags = %v, want %v", gotFlags, tt.wantFlags)
			}
			if !reflect.DeepEqual(gotPositional, tt.wantPositional) {
				t.Errorf("positional = %v, want %v", gotPositional, tt.wantPositional)
			}
		})
	}
}

func TestExitCodeFor(t *testing.T) {
	tests := []struct {
		name    string
		results []api.Result
		want    int
	}{
		{
			name:    "all up",
			results: []api.Result{{Status: "up"}, {Status: "up"}},
			want:    exitUp,
		},
		{
			name:    "one down among several up",
			results: []api.Result{{Status: "up"}, {Status: "down"}, {Status: "up"}},
			want:    exitDown,
		},
		{
			name:    "one error, no down",
			results: []api.Result{{Status: "up"}, {Status: "error"}},
			want:    exitError,
		},
		{
			name:    "down takes priority over error regardless of order",
			results: []api.Result{{Status: "error"}, {Status: "down"}},
			want:    exitDown,
		},
		{
			name:    "empty results",
			results: []api.Result{},
			want:    exitUp,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCodeFor(tt.results); got != tt.want {
				t.Errorf("exitCodeFor() = %d, want %d", got, tt.want)
			}
		})
	}
}
