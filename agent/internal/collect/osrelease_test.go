package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	text := "# comment\n\nNAME=\"Debian GNU/Linux\"\nVERSION=\"12 (bookworm)\"\nVERSION_ID=\"12\"\nPRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\n"
	if got := ParseOSRelease(text); got != "Debian GNU/Linux 12 (bookworm)" {
		t.Fatalf("pretty = %q", got)
	}
	fallback := "NAME=Alpine\nVERSION_ID=3.20\n"
	if got := ParseOSRelease(fallback); got != "Alpine 3.20" {
		t.Fatalf("fallback = %q", got)
	}
	quoted := "PRETTY_NAME=\"Name with \\\"quote\\\"\"\n"
	if got := ParseOSRelease(quoted); got != "Name with \"quote\"" {
		t.Fatalf("escaped = %q", got)
	}
	if ParseOSRelease("") != "" {
		t.Fatal("empty file must be empty")
	}
}

func TestReadOSVersionMissing(t *testing.T) {
	if got := ReadOSVersion(filepath.Join(t.TempDir(), "missing")); got != "" {
		t.Fatalf("missing = %q", got)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "os-release")
	if err := os.WriteFile(path, []byte("PRETTY_NAME=\"Test OS 1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadOSVersion(path); got != "Test OS 1" {
		t.Fatalf("got %q", got)
	}
}
