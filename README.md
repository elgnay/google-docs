# Google Docs Tools

A collection of command-line tools for working with Google Docs/Sheets and XLSX files.

## Tools

- **gdocs** - Download Google Docs and Sheets in various formats
- **xlsx** - List and export sheets from XLSX files

## Project Structure

```
.
├── cmd/
│   ├── gdocs/          # Google Docs/Sheets downloader
│   │   ├── main.go
│   │   └── README.md
│   └── xlsx/           # XLSX sheet processor
│       ├── main.go
│       └── README.md
├── bin/                # Built binaries (created by make)
├── Makefile           # Build automation
├── go.mod
└── README.md
```

## Quick Start

### Build All Tools

```bash
make build
```

This will create binaries in the `bin/` directory:
- `bin/gdocs`
- `bin/xlsx`

### Build Individual Tools

```bash
make gdocs    # Build only gdocs
make xlsx     # Build only xlsx
```

### Install to GOPATH

```bash
make install
```

## Tool: gdocs

Download Google Docs and Sheets in various formats (PDF, DOCX, XLSX, CSV, etc.).

**Documentation:** [cmd/gdocs/README.md](cmd/gdocs/README.md)

**Quick Example:**
```bash
bin/gdocs --file 1abc123xyz456 --format xlsx
```

---

## Tool: xlsx

List and export sheets from XLSX files to CSV or TXT format.

**Documentation:** [cmd/xlsx/README.md](cmd/xlsx/README.md)

**Quick Example:**
```bash
bin/xlsx list --file data.xlsx
bin/xlsx export --file data.xlsx --sheet "Sheet1"
```

---

## Development

### Project Layout

This project follows the standard Go project layout:
- `cmd/` - Main applications
- `bin/` - Compiled binaries (gitignored)
- Root level - Configuration files (go.mod, Makefile, etc.)

### Building from Source

```bash
# Download dependencies
make deps

# Build all tools
make build

# Build specific tool
make gdocs
make xlsx

# Clean build artifacts
make clean
```

### Contributing

When adding new tools:
1. Create a new directory under `cmd/`
2. Add build target to Makefile
3. Update main README.md
4. Add tool-specific README in the cmd subdirectory

## License

MIT
