package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteMetadata(t *testing.T) {
	p := filepath.Join(t.TempDir(), "evidence.json")
	e := evidence{GeneratedUTC: time.Now().UTC().Format(time.RFC3339), OS: "test", Architecture: "test", GoVersion: "go-test", CodexLogin: "unknown"}
	if err := writeMetadata(p, e); err != nil { t.Fatal(err) }
	b, err := os.ReadFile(p); if err != nil { t.Fatal(err) }
	if !strings.Contains(string(b), "\"os\": \"test\"") { t.Fatalf("metadata missing OS: %s", b) }
}

func TestCollectAndManifest(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.log")
	if err := os.WriteFile(input, []byte("actual test log\n"), 0600); err != nil { t.Fatal(err) }
	files, skipped, err := collect([]string{input}, filepath.Join(dir, "SHA256SUMS"), filepath.Join(dir, "evidence.json"))
	if err != nil { t.Fatal(err) }
	if skipped != 0 || len(files) != 1 { t.Fatalf("got files=%d skipped=%d", len(files), skipped) }
	manifest := filepath.Join(dir, "SHA256SUMS")
	if err := writeManifest(manifest, files); err != nil { t.Fatal(err) }
	b, err := os.ReadFile(manifest); if err != nil { t.Fatal(err) }
	if !strings.Contains(string(b), "input.log") { t.Fatalf("manifest missing input: %s", b) }
}

func TestSensitiveFileIsSkipped(t *testing.T) {
	p := filepath.Join(t.TempDir(), "private.log")
	if err := os.WriteFile(p, []byte("api_key=supersecretvalue123456789"), 0600); err != nil { t.Fatal(err) }
	files, skipped, err := collect([]string{p}, "SHA256SUMS", "evidence-pack.json")
	if err != nil { t.Fatal(err) }
	if len(files) != 0 || skipped != 1 { t.Fatalf("got files=%d skipped=%d; want 0,1", len(files), skipped) }
}

func TestMissingInputFails(t *testing.T) {
	if _, _, err := collect([]string{filepath.Join(t.TempDir(), "missing.log")}, "SHA256SUMS", "evidence-pack.json"); err == nil {
		t.Fatal("expected missing input error")
	}
}
