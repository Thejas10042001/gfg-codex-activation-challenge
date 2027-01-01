// evidence-pack collects local, non-secret environment evidence and hashes selected files.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

type evidence struct {
	GeneratedUTC string `json:"generated_utc"`
	OS string `json:"os"`
	Architecture string `json:"architecture"`
	GoVersion string `json:"go_version"`
	CodexFound bool `json:"codex_found"`
	CodexPath string `json:"codex_path,omitempty"`
	CodexVersion string `json:"codex_version,omitempty"`
	CodexLogin string `json:"codex_login_status"`
	SensitiveFilesSkipped int `json:"sensitive_files_skipped"`
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bsk-[a-z0-9_-]{20,}\b`),
	regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`),
	regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}\b`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._~+/=-]{16,}`),
	regexp.MustCompile(`-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)(password|passwd|api[_-]?key|access[_-]?token|refresh[_-]?token)\s*[:=]\s*["']?[^\s"'#]{8,}`),
}

const maxScanBytes = 32 << 20

func runSafe(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func codexEvidence() (found bool, path, version, login string) {
	login = "unknown (CLI status unavailable or unrecognized)"
	p, err := exec.LookPath("codex")
	if err != nil { return false, "", "", "codex binary not found on PATH" }
	found, path = true, p
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := runSafe(ctx, p, "--version"); err == nil && out != "" {
		version = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
		if len(version) > 160 { version = version[:160] }
	}
	ctxStatus, cancelStatus := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStatus()
	out, err := runSafe(ctxStatus, p, "login", "status")
	lower := strings.ToLower(out)
	switch {
	case strings.Contains(lower, "not logged in"), strings.Contains(lower, "not authenticated"):
		login = "not authenticated"
	case err == nil && (strings.Contains(lower, "logged in") || strings.Contains(lower, "authenticated")):
		login = "authenticated"
	}
	// Raw status output is intentionally discarded; it may contain account details.
	return
}

func hasSensitiveContent(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil { return false, err }
	if info.Size() > maxScanBytes { return true, nil } // Fail closed: do not hash unscanned large files.
	b, err := os.ReadFile(path)
	if err != nil { return false, err }
	for _, pattern := range secretPatterns {
		if pattern.Match(b) { return true, nil }
	}
	return false, nil
}

func collect(paths []string, outFile, metadataFile string) ([]string, int, error) {
	excluded := map[string]bool{}
	for _, p := range []string{outFile, metadataFile} {
		abs, err := filepath.Abs(p)
		if err == nil { excluded[filepath.Clean(abs)] = true }
	}
	var files []string
	skipped := 0
	seen := map[string]bool{}
	add := func(p string, fi os.FileInfo) error {
		if !fi.Mode().IsRegular() { return nil }
		abs, err := filepath.Abs(p)
		if err != nil { return err }
		abs = filepath.Clean(abs)
		if excluded[abs] || seen[abs] { return nil }
		sensitive, err := hasSensitiveContent(abs)
		if err != nil { return err }
		if sensitive { skipped++; return nil }
		seen[abs] = true
		files = append(files, abs)
		return nil
	}
	for _, input := range paths {
		info, err := os.Lstat(input)
		if err != nil { return nil, skipped, fmt.Errorf("%s: %w", input, err) }
		if info.IsDir() {
			err = filepath.WalkDir(input, func(p string, d os.DirEntry, walkErr error) error {
				if walkErr != nil { return walkErr }
				if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") && p != input { return filepath.SkipDir }
				if d.Type()&os.ModeSymlink != 0 || d.IsDir() { return nil }
				fi, err := d.Info()
				if err != nil { return err }
				return add(p, fi)
			})
			if err != nil { return nil, skipped, err }
		} else if info.Mode()&os.ModeSymlink == 0 {
			if err := add(input, info); err != nil { return nil, skipped, err }
		}
	}
	sort.Strings(files)
	return files, skipped, nil
}

func writeMetadata(path string, e evidence) error {
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil { return err }
	return os.WriteFile(path, append(b, '\n'), 0600)
}

func writeManifest(path string, files []string) error {
	cwd, err := os.Getwd()
	if err != nil { return err }
	var b strings.Builder
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil { return err }
		h := sha256.New()
		_, copyErr := io.Copy(h, f)
		closeErr := f.Close()
		if copyErr != nil { return copyErr }
		if closeErr != nil { return closeErr }
		name, err := filepath.Rel(cwd, p)
		if err != nil { name = p }
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(h.Sum(nil)), filepath.ToSlash(name))
	}
	return os.WriteFile(path, []byte(b.String()), 0600)
}

func main() {
	out := flag.String("out", "SHA256SUMS", "SHA-256 manifest output path")
	meta := flag.String("metadata", "evidence-pack.json", "environment evidence output path")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"README.md", "scheduler.js", "test.js", "dataset.json", "timetable.json", "VALIDATION.md"}
		if _, err := os.Stat("test-logs"); err == nil { paths = append(paths, "test-logs") }
	}
	found, codexPath, version, login := codexEvidence()
	e := evidence{GeneratedUTC: time.Now().UTC().Format(time.RFC3339), OS: runtime.GOOS, Architecture: runtime.GOARCH, GoVersion: runtime.Version(), CodexFound: found, CodexPath: codexPath, CodexVersion: version, CodexLogin: login}
	files, skipped, err := collect(paths, *out, *meta)
	if err != nil { fmt.Fprintln(os.Stderr, "collect:", err); os.Exit(1) }
	e.SensitiveFilesSkipped = skipped
	if err := writeMetadata(*meta, e); err != nil { fmt.Fprintln(os.Stderr, "metadata:", err); os.Exit(1) }
	metaAbs, err := filepath.Abs(*meta)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	files = append(files, metaAbs)
	sort.Strings(files)
	if err := writeManifest(*out, files); err != nil { fmt.Fprintln(os.Stderr, "manifest:", err); os.Exit(1) }
	fmt.Printf("OS: %s\nArchitecture: %s\nGo: %s\nUTC: %s\n", e.OS, e.Architecture, e.GoVersion, e.GeneratedUTC)
	if e.CodexFound {
		fmt.Printf("Codex binary: found (%s)\n", e.CodexPath)
		if e.CodexVersion != "" { fmt.Printf("Codex version: %s\n", e.CodexVersion) } else { fmt.Println("Codex version: unavailable") }
		fmt.Printf("Codex login status: %s\n", e.CodexLogin)
	} else { fmt.Println("Codex binary: not found on PATH") }
	fmt.Printf("Hashed files: %d\nSkipped sensitive/unscanned files: %d\nManifest: %s\nMetadata: %s\n", len(files)-1, skipped, *out, *meta)
	fmt.Println("Resubmission: attach the genuine Codex activation screenshot captured manually from your local Codex app; do not use a generated image.")
}
