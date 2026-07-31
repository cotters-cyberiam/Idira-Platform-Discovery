# Release Notes - v1.0.0

## Overview

Initial release of **Idira Platform Discovery**, a self-contained command-line tool written in Go that queries the CyberArk Platform Discovery API and lets you browse discovered platforms interactively.

The compiled binary has **no external runtime dependencies** - it is fully portable and requires only the operating system.

## Features

- Queries the Platform Discovery API for a given tenant:

  ```
  https://platform-discovery.cyberark.cloud/api/v2/services/subdomain/<your tenant>
  ```

- **Native interactive TUI** (no external tools required):
  - Enumerates all discovered platforms
  - Live preview of the highlighted platform's data as you navigate
  - Full data display on selection
  - `Esc` / `q` to quit the browser (full JSON is printed instead)
- **Plain JSON mode** (`-json`) - output the raw response without the interactive UI
- **Export to file** (`-o <path>`) - save the JSON response, pretty-printed
- **Coloured terminal output** for JSON
- **Friendly error messages** for network problems, timeouts, and unknown tenants
- Gracefully falls back to plain JSON output when the TUI cannot run (e.g. non-terminal stdin)

## Bug fixes

- Suppressed fzf not-found errors and fall back to indented JSON display when fzf is unavailable
- Replaced `exec.LookPath` with a manual PATH search to avoid Windows OS-level error dialogs
- User-friendly network error messages instead of raw Go error text
- `404` responses now report "tenant not found" instead of a generic HTTP error
- TUI preview pinned to the top of the terminal so list rows no longer clear the preview
- Correct platform enumeration for the API's map-of-objects response shape

## Requirements

- [Go](https://go.dev/dl/) 1.26 or newer (only needed to build from source)
- No runtime dependencies; the API endpoint is public and requires no authentication

## Installation

```sh
git clone https://github.com/cotters-cyberiam/Idira-Platform-Discovery.git
cd Idira-Platform-Discovery
go build -o idira-platform-discovery .
```

## Usage

```sh
idira-platform-discovery
```

Enter your tenant when prompted. See the `README.md` for the full CLI reference, including the `-json` and `-o` flags.
