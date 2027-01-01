# Local evidence-pack

This utility collects local environment metadata and SHA-256 hashes. It does not activate Codex, change Codex authentication, or create screenshots.

## Requirements

- Go 1.20 or later.
- Run from the repository root.

## Run

```powershell
go version
Set-Location .\tools\evidence-pack
go test ./...
go run . -- ..\..\README.md ..\..\scheduler.js ..\..\test.js ..\..\dataset.json ..\..\timetable.json ..\..\VALIDATION.md
```

The command creates `evidence-pack.json` and `SHA256SUMS` in `tools/evidence-pack`. To include actual local test logs, add their file or directory paths after the `--` separator, for example:

```powershell
go run . -- ..\..\README.md ..\..\scheduler.js ..\..\test.js ..\..\dataset.json ..\..\timetable.json ..\..\VALIDATION.md ..\..\test-logs
```

If no paths are supplied, it hashes the six standard submission files in the repository root and includes `test-logs` only if that directory exists. You can override output locations with `-out` and `-metadata` before `--`.

## What it records

- OS, CPU architecture, Go version, and UTC timestamp.
- Whether `codex` is on PATH.
- `codex --version` output (first line only, capped at 160 characters).
- A normalized Codex login state from `codex login status`. Raw login-status output is never printed or saved.

The tool never prints tokens, environment variables, configuration files, or raw authentication output. Login status may be `unknown` if the installed CLI does not support that command or its output cannot be safely recognized.

## Integrity manifest

`SHA256SUMS` contains SHA-256 digests for each selected regular file plus `evidence-pack.json`. The manifest does not hash itself. Directories are traversed recursively; `.git`, `node_modules`, and symlinks are skipped. Missing explicitly supplied paths cause a non-zero exit.

## Manual Codex UI evidence

If Avefold requires a screenshot of the actual local Codex activation:

1. Open the official Codex app or the Codex CLI terminal on your own machine.
2. Sign in using your own account through the official sign-in flow. Do not share credentials, tokens, or screenshots containing them.
3. In the app, show the signed-in/connected state. If using the CLI, run `codex login status` and `codex --version` in a terminal.
4. Capture the real screen using Windows Snipping Tool (`Win + Shift + S`) or the OS screenshot utility. Keep the app/terminal title and relevant status visible; do not crop or edit in a way that changes the evidence.
5. Save the original screenshot as PNG. Inspect it for email addresses, tokens, personal chats, private repository content, or other sensitive information. If sensitive data is visible, close or redact it before taking a new screenshot; do not submit secrets.
6. Keep the original screenshot unchanged after capture. Run evidence-pack with the screenshot path included so its hash is recorded.
7. Upload the actual screenshot only if the updated Avefold form explicitly asks for it. Do not use generated or mock images.

The utility cannot remotely activate Codex or capture the user's desktop. Its output is supporting environment and file-integrity evidence, not a substitute for UI proof.
