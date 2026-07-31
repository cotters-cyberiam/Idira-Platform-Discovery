# Idira Platform Discovery

A self-contained command-line tool that queries the CyberArk Platform Discovery API and lets you browse the discovered platforms interactively.

Built in Go with **no external dependencies** — the compiled binary is fully portable and requires nothing beyond the operating system.

## Features

- Queries the Platform Discovery API for a given tenant:

  ```
  https://platform-discovery.cyberark.cloud/api/v2/services/subdomain/<your tenant>
  ```

- **Interactive TUI** (native Go, no external tools required):
  - Enumerates all discovered platforms
  - Live preview of the highlighted platform's data as you navigate
  - Full data display on selection
- **Plain JSON mode** — output the raw response without the interactive UI
- **Export to file** — save the JSON response, pretty-printed
- **Coloured terminal output** for JSON
- **Friendly error messages** for network problems, timeouts, and unknown tenants
- Gracefully falls back to plain JSON output when the TUI can't run (e.g. non-terminal stdin)

## Requirements

- [Go](https://go.dev/dl/) 1.26 or newer (only needed to build from source)
- No runtime dependencies; the API endpoint is public and requires no authentication

## Installation

### Build from source

```sh
git clone https://github.com/<your-username>/idira-platform-discovery.git
cd idira-platform-discovery
go build -o idira-platform-discovery .
```

Or simply run it:

```sh
go run .
```

## Usage

Run the program and enter your tenant when prompted:

```sh
idira-platform-discovery
```

```
Enter your tenant: my-tenant
```

The tool then calls the Platform Discovery API and presents the results either in the interactive browser (default) or as JSON (see flags below).

### Command-line flags

| Flag | Description |
| --- | --- |
| `-o <path>` | Export the full JSON response to the specified file (pretty-printed) |
| `-json` | Output the JSON response directly and exit, skipping the interactive TUI |

### Interactive TUI

The default mode enumerates all discovered platforms in a list with a live preview pane.

| Key | Action |
| --- | --- |
| `↑` / `↓` | Navigate the platform list; the preview updates to show the highlighted platform's data |
| `Enter` | Select the highlighted platform and display all of its data |
| `Esc` / `q` | Quit the browser (the full JSON response is printed instead) |

## Examples

Export the response to a file:

```sh
idira-platform-discovery -o platforms.json
```

Print the raw JSON only:

```sh
idira-platform-discovery -json
```

Combine both — export the file and print JSON:

```sh
idira-platform-discovery -o platforms.json -json
```

## How it works

1. Prompts for the tenant name.
2. Queries `GET https://platform-discovery.cyberark.cloud/api/v2/services/subdomain/<tenant>` with a 30-second timeout.
3. If `-o` is given, writes the pretty-printed JSON response to the file.
4. If `-json` is given, prints the JSON and exits.
5. Otherwise it tries to enumerate platforms from the response:
   - Arrays of objects are treated as platform entries (labelled by a preferred key such as `name`, `id`, `platform`, etc.)
   - Objects whose values are themselves objects are treated as a map of platforms (e.g. `{"secrets_manager": {...}, "pcloud": {...}}`)
6. The interactive TUI lets you browse, preview, and select a platform.
7. If the response can't be parsed into platforms, the full JSON is printed instead.

## Error handling

- Unknown tenant → `tenant not found — check the tenant name you entered`
- Network/DNS failure → `could not reach the API — check your network connection and tenant name`
- Connection refused → `connection refused — the API may be unavailable`
- Timeout → `request timed out — check your network connection`
- Other non-200 responses → `API returned HTTP <code>`

## Testing

```sh
go test ./...
```

## Project layout

| File | Purpose |
| --- | --- |
| `main.go` | CLI entry point, flag parsing, tenant prompt |
| `api.go` | Platform Discovery API client and error mapping |
| `platforms.go` | Response parsing and platform enumeration |
| `output.go` | Coloured/pretty JSON printing and file export |
| `tui.go` | Native interactive terminal UI |

## License

MIT
