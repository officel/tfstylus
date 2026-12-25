package app

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestShouldColorize(t *testing.T) {
	tests := []struct {
		name    string
		isTTY   bool
		noColor bool
		env     map[string]string
		want    bool
	}{
		{
			name:  "tty enabled by default",
			isTTY: true,
			want:  true,
		},
		{
			name:  "non-tty disabled",
			isTTY: false,
			want:  false,
		},
		{
			name:    "no-color flag disables",
			isTTY:   true,
			noColor: true,
			want:    false,
		},
		{
			name:  "NO_COLOR non-empty disables",
			isTTY: true,
			env:   map[string]string{"NO_COLOR": "1"},
			want:  false,
		},
		{
			name:  "NO_COLOR empty string keeps color enabled",
			isTTY: true,
			env:   map[string]string{"NO_COLOR": ""},
			want:  true,
		},
		{
			name:  "TERM dumb disables",
			isTTY: true,
			env:   map[string]string{"TERM": "dumb"},
			want:  false,
		},
		{
			name:  "TERM xterm-256color keeps color enabled",
			isTTY: true,
			env:   map[string]string{"TERM": "xterm-256color"},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(key string) string {
				return tt.env[key]
			}
			if got := shouldColorize(tt.isTTY, tt.noColor, getenv); got != tt.want {
				t.Fatalf("shouldColorize(%t, %t, env) = %t, want %t", tt.isTTY, tt.noColor, got, tt.want)
			}
		})
	}
}

func TestIsTerminalWriter(t *testing.T) {
	var buf bytes.Buffer
	if isTerminalWriter(&buf) {
		t.Fatal("expected bytes.Buffer not to be a terminal writer")
	}

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = reader.Close()
		_ = writer.Close()
	}()
	if isTerminalWriter(writer) {
		t.Fatal("expected pipe writer not to be a terminal writer")
	}
}

func TestColorizerOutputs(t *testing.T) {
	plain := colorizer{enabled: false}
	colored := colorizer{enabled: true}

	unified := strings.Join([]string{
		"--- a/main.tf",
		"+++ b/main.tf",
		"@@ -1,3 +1,3 @@",
		" terraform {",
		"-  backend \"local\" {}",
		"+  required_version = \">= 1.0\"",
		" }",
		"",
	}, "\n")

	if got := plain.diff(unified); got != unified {
		t.Fatalf("plain diff modified output:\ngot:  %q\nwant: %q", got, unified)
	}
	gotDiff := colored.diff(unified)
	for _, wantSubstr := range []string{
		ansiBold + "--- a/main.tf" + ansiReset,
		ansiBold + "+++ b/main.tf" + ansiReset,
		ansiCyan + "@@ -1,3 +1,3 @@" + ansiReset,
		" terraform {",
		ansiRed + "-  backend \"local\" {}" + ansiReset,
		ansiGreen + "+  required_version = \">= 1.0\"" + ansiReset,
	} {
		if !strings.Contains(gotDiff, wantSubstr) {
			t.Fatalf("colored diff missing %q in:\n%s", wantSubstr, gotDiff)
		}
	}

	if got := plain.diffHeader("diff --git a/a.tf b/b.tf"); got != "diff --git a/a.tf b/b.tf" {
		t.Fatalf("plain diffHeader = %q", got)
	}
	if got := colored.diffHeader("diff --git a/a.tf b/b.tf"); got != ansiBold+"diff --git a/a.tf b/b.tf"+ansiReset {
		t.Fatalf("colored diffHeader = %q", got)
	}

	if got := plain.planWarning("main.tf:1:1", "ambiguous comment"); got != "main.tf:1:1: warning: skipped: ambiguous comment" {
		t.Fatalf("plain planWarning = %q", got)
	}
	if got := colored.planWarning("main.tf:1:1", "ambiguous comment"); !strings.Contains(got, ansiYellow) || !strings.Contains(got, "warning: skipped: ambiguous comment") {
		t.Fatalf("colored planWarning = %q", got)
	}

	if got := plain.planRename("variable.tf", "variables.tf", "file-name/variables", "reason"); got != "variable.tf: rename to variables.tf [file-name/variables] reason" {
		t.Fatalf("plain planRename = %q", got)
	}
	if got := colored.planRename("variable.tf", "variables.tf", "file-name/variables", "reason"); !strings.Contains(got, ansiCyan) || !strings.Contains(got, "variables.tf") {
		t.Fatalf("colored planRename = %q", got)
	}

	if got := plain.planChange("main.tf", 1, 2, "order_variable", "reason"); got != "main.tf:1:2: order_variable: reason" {
		t.Fatalf("plain planChange = %q", got)
	}
	if got := colored.planChange("main.tf", 1, 2, "order_variable", "reason"); !strings.Contains(got, ansiCyan) || !strings.Contains(got, "order_variable") {
		t.Fatalf("colored planChange = %q", got)
	}

	if got := plain.logLine("INFO", "starting plan"); got != "[INFO] starting plan" {
		t.Fatalf("plain logLine = %q", got)
	}
	for _, tc := range []struct {
		level string
		code  string
	}{
		{"INFO", ansiCyan},
		{"DEBUG", ansiYellow},
		{"TRACE", ansiGray},
	} {
		got := colored.logLine(tc.level, "msg")
		if !strings.Contains(got, tc.code+"["+tc.level+"]"+ansiReset+" msg") {
			t.Fatalf("colored logLine(%q) = %q", tc.level, got)
		}
	}
}

func TestNoColorFlagAllSubcommandsAndHelp(t *testing.T) {
	if !strings.Contains(usage, "--no-color") {
		t.Fatalf("usage does not mention --no-color:\n%s", usage)
	}
	for name, text := range subcommandUsages {
		if !strings.Contains(text, "--no-color") {
			t.Fatalf("subcommandUsages[%q] does not mention --no-color:\n%s", name, text)
		}
	}

	for _, args := range [][]string{
		{"version", "--no-color"},
		{"init", "--no-color", "--help"},
		{"plan", "--no-color", "--help"},
		{"apply", "--no-color", "--help"},
	} {
		var out, diag bytes.Buffer
		if err := RunWithWriters(args, &out, &diag, "1.2.3"); err != nil {
			t.Fatalf("RunWithWriters(%v) unexpected error: %v", args, err)
		}
	}

	var out bytes.Buffer
	if err := Run([]string{"plan", "--no-color=true"}, &out); err == nil {
		t.Fatal("expected error when passing value to --no-color")
	}
	if err := Run([]string{"plan", "-no-color"}, &out); err == nil {
		t.Fatal("expected unknown option error for -no-color")
	}
}
