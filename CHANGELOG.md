# Changelog

## [Unreleased]

### Added
- `README.md` documenting application capabilities, CLI flags, and TUI usage for GitHub publishing
- Initial Go module scaffold (`go.mod`)
- API client for Platform Discovery endpoint (`api.go`)
- JSON output with coloured terminal display (`output.go`)
- Export to file via `-o` flag (`output.go`)
- Native interactive TUI with keyboard navigation and preview pane (`tui.go`)
- `--json` flag to skip TUI and output raw JSON
- Comprehensive test suite for all packages

### Changed
- Removed external `fzf` dependency; interactive selection now uses a native Go TUI
- `extractPlatforms` now enumerates object keys as platform labels when the API returns a map with object values (e.g. `{"secrets_manager": {...}, "pcloud": {...}}`)

### Fixed
- Suppress fzf not-found errors; gracefully fall back to indented JSON display when fzf is unavailable
- Replace `exec.LookPath` with manual PATH search (`os.Stat`) to avoid Windows OS-level error dialogs from executable-search APIs
- Network errors now show user-friendly messages (e.g. "could not reach the API — check your network connection and tenant name") instead of raw Go error text
- 404 responses now show "tenant not found — check the tenant name you entered" instead of "API returned HTTP 404"
- TUI preview is now always pinned to the top of the terminal instead of following the selected list item position
