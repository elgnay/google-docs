# gdocs

A command-line tool to download Google Docs and Sheets in various formats.

## Features

- Download Google Docs in multiple formats: PDF, DOCX, HTML, TXT, ODT, RTF
- Download Google Sheets in multiple formats: XLSX, ODS, CSV, TSV, PDF
- OAuth2 authentication with token caching
- Automatic filename generation from document/spreadsheet title
- Custom output path support
- Extract file ID from Google Docs/Sheets URL automatically
- Auto-detect file type and default export format
- Support for both bare file IDs and full URLs

## Prerequisites

- Go 1.16 or higher
- Google Cloud Project with required APIs enabled
- OAuth2 credentials (credentials.json)

## Setup

### 1. Create Google Cloud Project

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select an existing one
3. Enable the following APIs:
   - Google Docs API
   - Google Sheets API
   - Google Drive API

### 2. Create OAuth2 Credentials

1. Go to "APIs & Services" > "Credentials"
2. Click "Create Credentials" > "OAuth client ID"
3. Choose "Desktop app" as the application type
4. Add `http://localhost:8080` to the "Authorized redirect URIs"
5. Download the credentials JSON file
6. Rename it to `credentials.json` and place it in the project root directory

### 3. Install Dependencies

From the project root:

```bash
go mod tidy
```

## Building

From the project root:

```bash
make gdocs
# Or: go build -o bin/gdocs ./cmd/gdocs
```

## Usage

### Basic Usage

You can use either a file ID or a full Google Docs/Sheets URL:

```bash
# Using file ID
bin/gdocs --file 1abc123xyz456

# Using full Google Docs URL
bin/gdocs --file "https://docs.google.com/document/d/1abc123xyz456/edit"

# Using full Google Sheets URL
bin/gdocs --file "https://docs.google.com/spreadsheets/d/1xyz789abc123/edit"
```

The tool auto-detects the file type and uses a sensible default format (PDF for Docs, XLSX for Sheets).

### Specify Export Format

```bash
# Export Google Doc as DOCX
bin/gdocs --file <FILE_ID_OR_URL> --format docx

# Export Google Sheet as CSV
bin/gdocs --file <FILE_ID_OR_URL> --format csv
```

### Custom Output Path

```bash
bin/gdocs --file <FILE_ID_OR_URL> --format pdf --output /path/to/output.pdf
```

### Available Formats

**Google Docs:**
- `pdf` - PDF (default for Docs)
- `docx` - Microsoft Word
- `html` - HTML
- `txt` - Plain text
- `odt` - OpenDocument Text
- `rtf` - Rich Text Format

**Google Sheets:**
- `xlsx` - Microsoft Excel (default for Sheets)
- `ods` - OpenDocument Spreadsheet
- `csv` - Comma-Separated Values
- `tsv` - Tab-Separated Values
- `pdf` - PDF

### Finding File ID

You can provide either the full URL or just the file ID. The file ID is found in the URL:

**Google Docs:**
```
https://docs.google.com/document/d/FILE_ID_HERE/edit
                                   ^^^^^^^^^^^^^
```

**Google Sheets:**
```
https://docs.google.com/spreadsheets/d/FILE_ID_HERE/edit
                                       ^^^^^^^^^^^^^
```

The tool automatically extracts the ID from URLs, so you can paste the entire URL directly.

## First Run - Authentication

On the first run, the tool will automatically:
1. Start a local HTTP server on port 8080
2. Open your default browser to the Google OAuth authorization page
3. Wait for you to authorize the application
4. Automatically capture the authorization code via the callback
5. Save the token to `token.json` for future use

The browser will show a success message when authorization is complete. You can then close the browser window and return to the terminal.

**Note:** If the browser doesn't open automatically, the tool will print the authorization URL. Simply copy and paste it into your browser.

Subsequent runs will use the cached token automatically without requiring re-authorization.

## Examples

### Google Docs

Download as PDF using document ID (default):
```bash
bin/gdocs --file 1abc123xyz456
```

Download using full URL:
```bash
bin/gdocs --file "https://docs.google.com/document/d/1abc123xyz456/edit"
```

Download as Word document:
```bash
bin/gdocs --file 1abc123xyz456 --format docx
```

Download from URL with custom filename:
```bash
bin/gdocs --file "https://docs.google.com/document/d/1abc123xyz456/edit" --format pdf --output "My Document.pdf"
```

### Google Sheets

Download as XLSX (default for Sheets):
```bash
bin/gdocs --file "https://docs.google.com/spreadsheets/d/1xyz789abc123/edit"
```

Download using bare file ID:
```bash
bin/gdocs --file 1xyz789abc123 --format xlsx
```

Download as CSV:
```bash
bin/gdocs --file 1xyz789abc123 --format csv
```

Download as Excel with custom filename:
```bash
bin/gdocs --file "https://docs.google.com/spreadsheets/d/1xyz789abc123/edit" --format xlsx --output "data.xlsx"
```

Download as TSV (Tab-Separated Values):
```bash
bin/gdocs --file 1xyz789abc123 --format tsv
```

## Troubleshooting

### "Unable to read credentials file"
Make sure `credentials.json` is in the project root directory.

### "Unable to retrieve document/spreadsheet"
Ensure you have access to the file with the Google account you authenticated with.

### "Format is not compatible with file type"
Make sure you're using a format appropriate for the file type (e.g., don't try to export a Sheet as DOCX).

### "Port 8080 already in use"
Another application is using port 8080. Either:
- Stop the other application
- Or modify the `redirectPort` constant in `main.go` to use a different port (and update your OAuth credentials accordingly)

### Browser doesn't open automatically
The tool will print the authorization URL. Copy and paste it into your browser manually.

### Token expired
Delete `token.json` and run the tool again to re-authenticate.

### Need to re-authorize with new scopes
If you previously authenticated without Sheets support, delete `token.json` and run the tool again to get a new token with the updated scopes.

### OAuth redirect URI mismatch error
Make sure `http://localhost:8080` is listed in your OAuth client's "Authorized redirect URIs" in the Google Cloud Console.

## How It Works

When you provide a bare file ID (without a URL), the tool:
1. Attempts to retrieve the file using the Google Sheets API
2. If that fails, tries the Google Docs API
3. As a last resort, uses the Google Drive API to determine the file type

This progressive fallback strategy ensures maximum compatibility with different file types and permission settings.

## License

MIT
