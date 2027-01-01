// evidence-pack collects local, non-secret environment evidence and hashes selected files.
// Run from the repository root: go run ./tools/evidence-pack [paths...]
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
	"runtime"
	"sort"
	"strings"
	"time"
)

type evidence struct {
	GeneratedUTC string `json:"generated_utc"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	GoVersion    string `json:"go_version"`
	CodexFound   bool   `json:"codex_found"`
	CodexPath    string `json:"codex_path,omitempty"`
	CodexVersion string `json:"codex_version,omitempty"`
	CodexLogin   string `json:"codex_login_status"`
}

func runSafe(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func codexEvidence() (found bool, path, version, login string) {
	login = "unknown (CLI status command unavailable or unrecognized)"
	p, err := exec.LookPath("codex")
	if err != nil {
		return false, "", "", "codex binary not found"
	}
	found, path = true, p
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := runSafe(ctx, p, "--version"); err == nil {
		// Version output is expected to be non-secret. Limit it to one short line.
		version = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
		if len(version) > 160 {
			version = version[:160]
		}
	}
	ctxStatus, cancelStatus := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelStatus()
	out, err := runSafe(ctxStatus, p, "login", "status")
	lower := strings.ToLower(out)
	if strings.Contains(lower, "not logged in") || strings.Contains(lower, "not authenticated") {
		login = "not authenticated"
	} else if err == nil && (strings.Contains(lower, "logged in") || strings.Contains(lower, "authenticated")) {
		login = "authenticated"
	}
	// Never print or persist raw login-status output; it may contain account details.
	return
}

func collect(paths []string, outFile, metadataFile string) ([]string, error) {
	excluded := map[string]bool{}
	for _, p := range []string{outFile, metadataFile} {
		abs, err := filepath.Abs(p)
		if err == nil {
			excluded[filepath.Clean(abs)] = true
		}
	}
	var files []string
	seen := map[string]bool{}
	for _, input := range paths {
		info, err := os.Lstat(input)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", input, err)
		}
		add := func(p string, fi os.FileInfo) error {
			if !fi.Mode().IsRegular() {
				return nil
			}
			abs, err := filepath.Abs(p)
			if err != nil {
				return err
			}
			abs = filepath.Clean(abs)
			if excluded[abs] || seen[abs] {
				return nil
			}
			seen[abs] = true
			files = append(files, abs)
			return nil
		}
		if info.IsDir() {
			err = filepath.WalkDir(input, func(p string, d os.DirEntry, walkErr error) error {
				if walkErr != nil { return walkErr }
				if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") && p != input {
					return filepath.SkipDir
				}
				if d.Type()&os.ModeSymlink != 0 { return nil }
				if d.IsDir() { return nil }
				fi, err := d.Info()
				if err != nil { return err }
				return add(p, fi)
			})
			if err != nil { return nil, err }
		} else if info.Mode()&os.ModeSymlink == 0 {
			if err := add(input, info); err != nil { return nil, err }
		}
	}
	sort.Strings(files)
	return files, nil
}

func writeMetadata(path string, e evidence) error {
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil { return err }
	b = append(b, '\n')
	return os.WriteFile(path, b, 0644)
}

func writeManifest(path string, files []string) error {
	var b strings.Builder
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil { return err }
		h := sha256.New()
		_, copyErr := io.Copy(h, f)
		closeErr := f.Close()
		if copyErr != nil { return copyErr }
		if closeErr != nil { return closeErr }
		rel, err := filepath.Rel(".", p)
		if err != nil { return err }
		fmt.Fprintf(&b, "%s  %s\n", hex.EncodeToString(h.Sum(nil)), filepath.ToSlash(rel))
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func main() {
	out := flag.String("out", "SHA256SUMS", "SHA-256 manifest output path")
	meta := flag.String("metadata", "evidence-pack.json", "environment evidence JSON output path")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"README.md", "scheduler.js", "test.js", "dataset.json", "timetable.json", "VALIDATION.md"}
		if _, err := os.Stat("test-logs"); err == nil { paths = append(paths, "test-logs") }
	}
	found, codexPath, version, login := codexEvidence()
	e := evidence{
		GeneratedUTC: time.Now().UTC().Format(time.RFC3339),
		OS: runtime.GOOS, Architecture: runtime.GOARCH, GoVersion: runtime.Version(),
		CodexFound: found, CodexPath: codexPath, CodexVersion: version, CodexLogin: login,
	}
	if err := writeMetadata(*meta, e); err != nil {
		fmt.Fprintln(os.Stderr, "metadata:", err); os.Exit(1)
	}
	files, err := collect(paths, *out, *meta)
	if err != nil {
		fmt.Fprintln(os.Stderr, "collect:", err); os.Exit(1)
	}
	metaAbs, err := filepath.Abs(*meta)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	files = append(files, metaAbs)
	sort.Strings(files)
	if err := writeManifest(*out, files); err != nil {
		fmt.Fprintln(os.Stderr, "manifest:", err); os.Exit(1)
	}
	fmt.Printf("OS: %s\nArchitecture: %s\nGo: %s\nUTC: %s\n", e.OS, e.Architecture, e.GoVersion, e.GeneratedUTC)
	if e.CodexFound {
		fmt.Printf("Codex binary: found (%s)\n", e.CodexPath)
		if e.CodexVersion != "" { fmt.Printf("Codex version: %s\n", e.CodexVersion) } else { fmt.Println("Codex version: unavailable") }
		fmt.Printf("Codex login status: %s\n", e.CodexLogin)
	} else { fmt.Println("Codex binary: not found on PATH") }
	fmt.Printf("Hashed files: %d\nManifest: %s\nMetadata: %s\n", len(files), *out, *meta)
}

