package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultOutputAndEarlyFailures(t *testing.T) {
	t.Setenv(WordlistEnv, "")
	var stdout bytes.Buffer
	if err := Run(nil, &stdout, io.Discard); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 2 || len(strings.Fields(lines[0])) != 5 {
		t.Fatalf("unexpected defaults output: %q", stdout.String())
	}
	if parts := strings.Split(lines[1], "-"); len(parts) != 6 || parts[0] != "sk" {
		t.Fatalf("unexpected default password: %q", lines[1])
	}
	for _, args := range [][]string{{"3"}, {"--word=101"}, {"--count=1001"}, {"101"}, {"5", "1001"}, {"-h"}} {
		stdout.Reset()
		if err := Run(args, &stdout, io.Discard); err == nil {
			t.Fatalf("expected a parse error or help result for %q", args)
		}
		if stdout.Len() != 0 {
			t.Fatalf("invalid options produced output: %q", stdout.String())
		}
	}
	if err := Run(nil, errorWriter{}, io.Discard); err == nil {
		t.Fatal("output write failure ignored")
	}
}

func TestInvalidOptionsFailBeforeLoading(t *testing.T) {
	// The wordlist path does not exist. Argument validation must run first.
	missing := filepath.Join(t.TempDir(), "missing.txt")
	err := Run([]string{"--word=3", "--wordlist=" + missing}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "words must be") {
		t.Fatalf("expected an option error, got %v", err)
	}
}

const customList = "arch\tarch\tarch\nbark\tbark\tbark\ncalm\tcalm\tcalm\ndawn\tdawn\tdawn\n"

var customWordSet = map[string]struct{}{
	"arch": {},
	"bark": {},
	"calm": {},
	"dawn": {},
}

func TestRunWithWordlistFile(t *testing.T) {
	path := writeList(t, customList)
	var stdout bytes.Buffer
	if err := Run([]string{"--wordlist", path, "--word", "4", "--count", "2"}, &stdout, io.Discard); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 5 || lines[2] != "" {
		t.Fatalf("unexpected output blocks: %q", stdout.String())
	}
	for _, line := range []string{lines[0], lines[3]} {
		for _, text := range strings.Fields(line) {
			if _, ok := customWordSet[text]; !ok {
				t.Fatalf("word %q does not come from the custom wordlist", text)
			}
		}
	}
	for _, line := range []string{lines[1], lines[4]} {
		parts := strings.Split(line, "-")
		if len(parts) != 5 || parts[0] != "sk" {
			t.Fatalf("unexpected password: %q", line)
		}
		for _, code := range parts[1:] {
			if _, ok := customWordSet[code]; !ok {
				t.Fatalf("code %q does not come from the custom wordlist", code)
			}
		}
	}
}

func TestRunReadsWordlistEnv(t *testing.T) {
	t.Setenv(WordlistEnv, writeList(t, customList))
	var stdout bytes.Buffer
	if err := Run([]string{"--word=4"}, &stdout, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, text := range strings.Fields(strings.Split(stdout.String(), "\n")[0]) {
		if _, ok := customWordSet[text]; !ok {
			t.Fatalf("word %q does not come from $%s", text, WordlistEnv)
		}
	}
}

func TestRunWordlistErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.txt")
	if err := Run([]string{"--wordlist=" + missing}, io.Discard, io.Discard); err == nil {
		t.Fatal("missing wordlist accepted")
	}
	bad := writeList(t, "alpha\talpha\n")
	if err := Run([]string{"--wordlist=" + bad}, io.Discard, io.Discard); err == nil {
		t.Fatal("malformed wordlist accepted")
	}
}

func TestCLIOutput(t *testing.T) {
	t.Setenv(WordlistEnv, "")
	var stdout, stderr bytes.Buffer
	if err := Run([]string{"--word=4", "--count=2", "--format=2"}, &stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 5 || lines[2] != "" || len(strings.Fields(lines[0])) != 4 || len(strings.Fields(lines[3])) != 4 {
		t.Fatalf("invalid two-line blocks: %q", stdout.String())
	}
	for _, index := range []int{1, 4} {
		parts := strings.Split(lines[index], "-")
		if len(parts) != 6 || parts[0] != "sk" {
			t.Fatalf("invalid sk format: %q", lines[index])
		}
		suffix := parts[5]
		if len(suffix) != 2 || suffix[0] < '0' || suffix[0] > '9' || suffix[1] < 'A' || suffix[1] > 'Z' {
			t.Fatalf("invalid suffix: %q", suffix)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected diagnostics: %s", &stderr)
	}
}

func TestOfflineRunWithoutDataFiles(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "must-not-be-created")
	for _, name := range []string{"HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, missing)
	}
	t.Setenv(WordlistEnv, "")
	var stdout bytes.Buffer
	if err := Run([]string{"--word=4"}, &stdout, io.Discard); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 2 || len(strings.Fields(lines[0])) != 4 {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("generation must not create cache or data directories: %v", err)
	}
}

func writeList(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) { return 0, errors.New("write failure") }
