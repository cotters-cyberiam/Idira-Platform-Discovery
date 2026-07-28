# Plan — Idira Platform Discovery

## Goal
Build a self-contained Go CLI app that queries the CyberArk Platform Discovery API and optionally uses `fzf` for interactive browsing.

## Steps

### 1. Scaffold Go module
- `go mod init github.com/.../idira-platform-discovery`
- Create `main.go` entry point

### 2. Implement core logic
- Prompt user for tenant name via stdin
- Call `GET https://platform-discovery.cyberark.cloud/api/v2/services/subdomain/<tenant>`
- Display raw JSON response (with standard indentation)

### 3. Detect `fzf`
- Use `exec.LookPath("fzf")` to check if `fzf` is in PATH
- **Without fzf:** print raw JSON, exit
- **With fzf:** pipe platform list into `fzf`, show details on selection

### 4. Interactive mode (with fzf)
- Parse JSON response to extract platform names/IDs
- Pipe platform list to `os/exec` running `fzf`
- Use `--preview` to show full data for highlighted entry
- On selection, print full data for chosen platform

### 5. Tests
- Write unit tests for core functions (API call, fzf detection, output formatting)
- Ensure all tests pass

### 6. Changelog & commits
- Update `CHANGELOG.md` after each change
- Commit each logical change with descriptive messages

## Pre-development questions
- API authentication method?
- Response schema / sample payload?
- Target OS?
- Coloured output?
- Export support?
- Raw vs formatted JSON?
