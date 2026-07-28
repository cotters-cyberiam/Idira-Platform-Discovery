# Changelog

## [Unreleased]

### Added
- Initial Go module scaffold (`go.mod`)
- API client for Platform Discovery endpoint (`api.go`)
- fzf availability detection (`fzf.go`)
- Interactive fzf mode with preview (`interactive.go`)
- JSON output with coloured terminal display (`output.go`)
- Export to file via `-o` flag (`output.go`)
- Comprehensive test suite for all packages

### Fixed
- Suppress fzf not-found errors; gracefully fall back to indented JSON display when fzf is unavailable
- Replace `exec.LookPath` with manual PATH search (`os.Stat`) to avoid Windows OS-level error dialogs from executable-search APIs

### Changed
- `extractPlatforms` now enumerates object keys as platform labels when the API returns a map with object values (e.g. `{"secrets_manager": {...}, "pcloud": {...}}`)
- fzf input lines now include an index prefix with `:` delimiter; preview uses `{1}` (field index) instead of `{n}` (line number) for reliable file lookup
