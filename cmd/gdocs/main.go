package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/docs/v1"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

const (
	credentialsFile = "credentials.json"
	tokenFile       = "token.json"
	redirectPort    = "8080"
)

type ExportFormat string

const (
	// Document formats
	FormatPDF  ExportFormat = "pdf"
	FormatDOCX ExportFormat = "docx"
	FormatHTML ExportFormat = "html"
	FormatTXT  ExportFormat = "txt"
	FormatODT  ExportFormat = "odt"
	FormatRTF  ExportFormat = "rtf"
	// Spreadsheet formats
	FormatXLSX ExportFormat = "xlsx"
	FormatODS  ExportFormat = "ods"
	FormatCSV  ExportFormat = "csv"
	FormatTSV  ExportFormat = "tsv"
)

type FileType string

const (
	TypeDocument    FileType = "document"
	TypeSpreadsheet FileType = "spreadsheet"
)

var mimeTypes = map[ExportFormat]string{
	// Document formats
	FormatPDF:  "application/pdf",
	FormatDOCX: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	FormatHTML: "text/html",
	FormatTXT:  "text/plain",
	FormatODT:  "application/vnd.oasis.opendocument.text",
	FormatRTF:  "application/rtf",
	// Spreadsheet formats
	FormatXLSX: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	FormatODS:  "application/vnd.oasis.opendocument.spreadsheet",
	FormatCSV:  "text/csv",
	FormatTSV:  "text/tab-separated-values",
}

var formatFileTypes = map[ExportFormat]FileType{
	FormatPDF:  TypeDocument,
	FormatDOCX: TypeDocument,
	FormatHTML: TypeDocument,
	FormatTXT:  TypeDocument,
	FormatODT:  TypeDocument,
	FormatRTF:  TypeDocument,
	FormatXLSX: TypeSpreadsheet,
	FormatODS:  TypeSpreadsheet,
	FormatCSV:  TypeSpreadsheet,
	FormatTSV:  TypeSpreadsheet,
}

func main() {
	fileID := flag.String("file", "", "Google Docs/Sheets ID or URL (required)")
	format := flag.String("format", "", "Export format (auto-detects if not specified)\nDocs: pdf, docx, html, txt, odt, rtf\nSheets: xlsx, ods, csv, tsv, pdf")
	output := flag.String("output", "", "Output file path (optional, defaults to file title)")
	flag.Parse()

	if *fileID == "" {
		log.Fatal("Error: --file flag is required\nUsage: google-docs-downloader --file <FILE_ID_OR_URL> [--format <FORMAT>] [--output <FILE>]")
	}

	// Extract file ID and type from URL
	extractedID, fileType := extractFileID(*fileID)
	if extractedID == "" {
		log.Fatal("Error: Unable to extract file ID from the provided input")
	}

	// Determine export format
	var exportFormat ExportFormat
	if *format != "" {
		exportFormat = ExportFormat(strings.ToLower(*format))
		if _, ok := mimeTypes[exportFormat]; !ok {
			log.Fatalf("Invalid format: %s", *format)
		}
	} else {
		// Auto-detect format based on file type
		if fileType == TypeSpreadsheet {
			exportFormat = FormatXLSX
		} else {
			exportFormat = FormatPDF
		}
		fmt.Printf("Auto-detected format: %s\n", exportFormat)
	}

	// Validate format matches file type
	if formatFileTypes[exportFormat] != fileType && fileType != "" {
		log.Fatalf("Format %s is not compatible with %s files", exportFormat, fileType)
	}

	ctx := context.Background()

	// Get authenticated HTTP client
	client, err := getClient(ctx)
	if err != nil {
		log.Fatalf("Unable to get client: %v", err)
	}

	// Create Drive service
	driveService, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to create Drive service: %v", err)
	}

	// Get file metadata and title
	var title string
	if fileType == TypeDocument {
		docsService, err := docs.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			log.Fatalf("Unable to create Docs service: %v", err)
		}
		doc, err := docsService.Documents.Get(extractedID).Do()
		if err != nil {
			log.Fatalf("Unable to retrieve document: %v", err)
		}
		title = doc.Title
	} else if fileType == TypeSpreadsheet {
		sheetsService, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			log.Fatalf("Unable to create Sheets service: %v", err)
		}
		spreadsheet, err := sheetsService.Spreadsheets.Get(extractedID).Do()
		if err != nil {
			log.Fatalf("Unable to retrieve spreadsheet: %v", err)
		}
		title = spreadsheet.Properties.Title
	} else {
		// File type unknown - try Sheets API first, then Docs API, then Drive API
		sheetsService, err := sheets.NewService(ctx, option.WithHTTPClient(client))
		if err != nil {
			log.Fatalf("Unable to create Sheets service: %v", err)
		}
		spreadsheet, err := sheetsService.Spreadsheets.Get(extractedID).Do()
		if err == nil {
			// It's a spreadsheet
			title = spreadsheet.Properties.Title
			fileType = TypeSpreadsheet
		} else {
			// Try Docs API
			docsService, err := docs.NewService(ctx, option.WithHTTPClient(client))
			if err != nil {
				log.Fatalf("Unable to create Docs service: %v", err)
			}
			doc, err := docsService.Documents.Get(extractedID).Do()
			if err == nil {
				// It's a document
				title = doc.Title
				fileType = TypeDocument
			} else {
				// Last resort: use Drive API
				file, err := driveService.Files.Get(extractedID).Fields("name,mimeType").Do()
				if err != nil {
					log.Fatalf("Unable to retrieve file: %v\nTried Sheets, Docs, and Drive APIs", err)
				}
				title = file.Name

				// Determine file type from MIME type
				switch file.MimeType {
				case "application/vnd.google-apps.document":
					fileType = TypeDocument
				case "application/vnd.google-apps.spreadsheet":
					fileType = TypeSpreadsheet
				}
			}
		}
	}

	// Determine output filename
	outputPath := *output
	if outputPath == "" {
		outputPath = sanitizeFilename(title) + "." + string(exportFormat)
	}

	fmt.Printf("Downloading '%s' as %s...\n", title, exportFormat)

	// Export file
	resp, err := driveService.Files.Export(extractedID, mimeTypes[exportFormat]).Download()
	if err != nil {
		log.Fatalf("Unable to export file: %v", err)
	}
	defer resp.Body.Close()

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		log.Fatalf("Unable to create output file: %v", err)
	}
	defer outFile.Close()

	// Write content to file
	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		log.Fatalf("Unable to write to file: %v", err)
	}

	fmt.Printf("Successfully downloaded to: %s\n", outputPath)
}

// getClient retrieves a token, saves the token, then returns the generated client
func getClient(ctx context.Context) (*http.Client, error) {
	// Read credentials file
	b, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read credentials file: %v\nPlease create '%s' with your OAuth2 credentials", err, credentialsFile)
	}

	// Parse credentials with appropriate scopes
	config, err := google.ConfigFromJSON(b,
		docs.DocumentsReadonlyScope,
		sheets.SpreadsheetsReadonlyScope,
		drive.DriveReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse credentials: %v", err)
	}

	// Try to load token from file
	tok, err := tokenFromFile(tokenFile)
	if err != nil {
		tok, err = getTokenFromWeb(config)
		if err != nil {
			return nil, err
		}
		saveToken(tokenFile, tok)
	}

	return config.Client(ctx, tok), nil
}

// getTokenFromWeb requests a token from the web, then returns the retrieved token
func getTokenFromWeb(config *oauth2.Config) (*oauth2.Token, error) {
	// Update redirect URL to use local server
	config.RedirectURL = fmt.Sprintf("http://localhost:%s", redirectPort)

	// Create channel to receive authorization code
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	// Create a new ServeMux for this request
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			fmt.Fprintf(w, "Error: No authorization code received")
			select {
			case errChan <- fmt.Errorf("no authorization code received"):
			default:
			}
			return
		}

		// Send success response to browser
		fmt.Fprintf(w, `
			<html>
			<head><title>Authorization Successful</title></head>
			<body style="font-family: Arial, sans-serif; text-align: center; padding: 50px;">
				<h1 style="color: green;">✓ Authorization Successful!</h1>
				<p>You can close this window and return to the terminal.</p>
			</body>
			</html>
		`)

		// Send code back to main thread (non-blocking)
		select {
		case codeChan <- code:
		default:
		}
	})

	// Start local HTTP server to handle OAuth callback
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", redirectPort),
		Handler: mux,
	}

	// Start server in background
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			select {
			case errChan <- fmt.Errorf("server error: %v", err):
			default:
			}
		}
	}()

	// Generate authorization URL
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)

	fmt.Println("Opening browser for authorization...")
	fmt.Printf("\nIf the browser doesn't open automatically, visit this URL:\n%v\n\n", authURL)
	fmt.Printf("Waiting for authorization on http://localhost:%s...\n", redirectPort)

	// Try to open browser automatically
	openBrowser(authURL)

	// Wait for code or error
	var authCode string
	select {
	case code := <-codeChan:
		authCode = code
	case err := <-errChan:
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		server.Shutdown(ctx)
		return nil, err
	}

	// Shutdown server gracefully
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	server.Shutdown(ctx)

	// Exchange code for token
	tok, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve token from web: %v", err)
	}

	fmt.Println("✓ Authorization successful!")
	return tok, nil
}

// openBrowser attempts to open the default browser with the given URL
func openBrowser(url string) {
	var err error
	switch {
	case fileExists("/usr/bin/xdg-open"): // Linux
		err = exec.Command("xdg-open", url).Start()
	case fileExists("/usr/bin/open"): // macOS
		err = exec.Command("open", url).Start()
	default: // Windows and fallback
		err = exec.Command("cmd", "/c", "start", url).Start()
	}

	if err != nil {
		// Silently fail if browser can't be opened
		// User will use the printed URL
	}
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// tokenFromFile retrieves a token from a local file
func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}

// saveToken saves a token to a file path
func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("Saving credential file to: %s\n", path)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Unable to cache oauth token: %v", err)
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}

// extractFileID extracts the file ID and type from a Google Docs/Sheets URL or returns the input if it's already an ID
func extractFileID(input string) (string, FileType) {
	// Trim whitespace
	input = strings.TrimSpace(input)

	// If it doesn't look like a URL, assume it's already a file ID
	if !strings.Contains(input, "://") && !strings.Contains(input, "docs.google.com") {
		return input, ""
	}

	// Parse as URL
	parsedURL, err := url.Parse(input)
	if err != nil {
		// If parsing fails, try to extract ID with regex
		id, fileType := extractIDWithRegex(input)
		return id, fileType
	}

	// Detect file type and extract ID from path
	var fileType FileType
	var idRegex *regexp.Regexp

	if strings.Contains(parsedURL.Path, "/document/") {
		fileType = TypeDocument
		idRegex = regexp.MustCompile(`/document/d/([a-zA-Z0-9-_]+)`)
	} else if strings.Contains(parsedURL.Path, "/spreadsheets/") {
		fileType = TypeSpreadsheet
		idRegex = regexp.MustCompile(`/spreadsheets/d/([a-zA-Z0-9-_]+)`)
	} else {
		// Try generic pattern
		idRegex = regexp.MustCompile(`/d/([a-zA-Z0-9-_]+)`)
	}

	matches := idRegex.FindStringSubmatch(parsedURL.Path)
	if len(matches) > 1 {
		return matches[1], fileType
	}

	// Try with regex as fallback
	return extractIDWithRegex(input)
}

// extractIDWithRegex extracts file ID and type using regex patterns
func extractIDWithRegex(input string) (string, FileType) {
	// Match various Google Docs/Sheets URL patterns
	patterns := []struct {
		regex    string
		fileType FileType
	}{
		{`/document/d/([a-zA-Z0-9-_]+)`, TypeDocument},
		{`/spreadsheets/d/([a-zA-Z0-9-_]+)`, TypeSpreadsheet},
		{`docs\.google\.com/document/[^/]*/([a-zA-Z0-9-_]+)`, TypeDocument},
		{`docs\.google\.com/spreadsheets/[^/]*/([a-zA-Z0-9-_]+)`, TypeSpreadsheet},
		{`[?&]id=([a-zA-Z0-9-_]+)`, ""},
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern.regex)
		matches := re.FindStringSubmatch(input)
		if len(matches) > 1 {
			return matches[1], pattern.fileType
		}
	}

	// If no pattern matches, return the input as-is (might be a plain ID)
	return input, ""
}

// sanitizeFilename removes or replaces invalid characters from filenames
func sanitizeFilename(name string) string {
	// Replace invalid characters with underscores
	invalid := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	result := name
	for _, char := range invalid {
		result = strings.ReplaceAll(result, char, "_")
	}
	return strings.TrimSpace(result)
}
