package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	text := "# comment\n\nNAME=\"Debian GNU/Linux\"\nVERSION=\"13 (trixie)\"\nVERSION_ID=\"13\"\nVERSION_CODENAME=trixie\nDEBIAN_VERSION_FULL=13.8\nID=debian\nPRETTY_NAME=\"Debian GNU/Linux 13 (trixie)\"\n"
	if got := ParseOSRelease(text); got != "debian 13.8" {
		t.Fatalf("debian = %q", got)
	}
	ubuntu := "ID=ubuntu\nVERSION_ID=\"24.04\"\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\n"
	if got := ParseOSRelease(ubuntu); got != "ubuntu 24.04" {
		t.Fatalf("ubuntu = %q", got)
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
	if err := os.WriteFile(path, []byte("ID=debian\nDEBIAN_VERSION_FULL=13.8\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadOSVersion(path); got != "debian 13.8" {
		t.Fatalf("got %q", got)
	}
}
