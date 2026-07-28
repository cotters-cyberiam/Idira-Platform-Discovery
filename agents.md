# AGENTS.md

## Project: Idira Platform Discovery

### Overview
Build a self-contained command-line application in **Go**.

### Requirements

#### General
- The application must be written in Go.
- The application must be completely self-contained.
- The compiled executable must be fully portable and have no external runtime dependencies beyond the operating system.
- Do not make assumptions about API responses, fields, schemas, or behaviour.
- Do not invent data or functionality.
- If any required information is missing or unclear, always ask for clarification.

#### User Input
On startup, prompt the user for:

```text
<your tenant>
```

#### Platform Discovery API
Query the following endpoint:

```text
https://platform-discovery.cyberark.cloud/api/v2/services/subdomain/<your tenant>
```

Use the value supplied by the user to replace `<your tenant>`.

#### fzf Detection
Check whether `fzf` is available in the system path.

Reference:

- https://github.com/junegunn/fzf

### Behaviour Without fzf

If `fzf` is not installed:

1. Call the Platform Discovery API.
2. Display all output returned by the request.
3. Do not attempt to format, filter, or interpret the data unless explicitly specified outside of standard json indentation

### Behaviour With fzf

If `fzf` is installed:

1. Call the Platform Discovery API.
2. Enumerate all discovered platforms.
3. Present the platforms in an interactive `fzf` selection list.
4. As the user moves the cursor up and down through the list:
   - Display all associated data for the currently highlighted platform.
5. When a platform is selected:
   - Display all available data associated with that platform.

### Constraints

- Do not make up API fields.
- Do not assume response structures.
- Do not hardcode tenant values.
- Do not hardcode platform names.
- Do not introduce additional dependencies unless explicitly approved.
- Always ask for clarification when required information is unavailable.
- Make sure that an appropriate number of tests are written and that they all pass after each code change
- After each code change, write to a changelog.md file and also commit the change to the configured git repo using the git cli utiity

### Questions to Ask Before Development

If any of the following are unknown, ask:

- Expected API authentication method (if any).
- Response schema or sample payload.
- Target operating systems.
- Whether coloured terminal output is required.
- Whether exporting results should be supported.
- Whether JSON should be displayed raw or formatted.