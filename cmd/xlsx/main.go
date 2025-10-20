package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

func main() {
	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	exportCmd := flag.NewFlagSet("export", flag.ExitOnError)

	// List command flags
	listFile := listCmd.String("file", "", "XLSX file to list sheets from (required)")

	// Export command flags
	exportFile := exportCmd.String("file", "", "XLSX file to export from (required)")
	exportSheet := exportCmd.String("sheet", "", "Sheet name to export (required)")
	exportOutput := exportCmd.String("output", "", "Output file path (optional, defaults to sheet name)")
	exportFormat := exportCmd.String("format", "csv", "Export format: csv, txt (tab-separated)")

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		listCmd.Parse(os.Args[2:])
		if *listFile == "" {
			log.Fatal("Error: --file flag is required\nUsage: xlsx list --file <FILE>")
		}
		listSheets(*listFile)

	case "export":
		exportCmd.Parse(os.Args[2:])
		if *exportFile == "" || *exportSheet == "" {
			log.Fatal("Error: --file and --sheet flags are required\nUsage: xlsx export --file <FILE> --sheet <SHEET_NAME> [--output <FILE>] [--format <FORMAT>]")
		}
		exportSheet := exportSheetFunc(*exportFile, *exportSheet, *exportOutput, *exportFormat)
		if exportSheet != nil {
			log.Fatal(exportSheet)
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("xlsx - XLSX file sheet operations tool")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  xlsx list --file <FILE>")
	fmt.Println("  xlsx export --file <FILE> --sheet <SHEET_NAME> [--output <FILE>] [--format <FORMAT>]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  list      List all sheets in an XLSX file")
	fmt.Println("  export    Export a specific sheet to CSV or TXT")
	fmt.Println()
	fmt.Println("Export formats:")
	fmt.Println("  csv       Comma-separated values (default)")
	fmt.Println("  txt       Tab-separated values")
}

func listSheets(filename string) {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		log.Fatalf("Unable to open file: %v", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		fmt.Println("No sheets found in the file")
		return
	}

	fmt.Printf("Sheets in '%s':\n", filename)
	for i, sheet := range sheets {
		fmt.Printf("%d. %s\n", i+1, sheet)
	}
}

func exportSheetFunc(filename, sheetName, output, format string) error {
	f, err := excelize.OpenFile(filename)
	if err != nil {
		return fmt.Errorf("unable to open file: %v", err)
	}
	defer f.Close()

	// Check if sheet exists
	sheets := f.GetSheetList()
	sheetExists := false
	for _, s := range sheets {
		if s == sheetName {
			sheetExists = true
			break
		}
	}
	if !sheetExists {
		return fmt.Errorf("sheet '%s' not found in file", sheetName)
	}

	// Get all rows from the sheet
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return fmt.Errorf("unable to read sheet: %v", err)
	}

	// Determine output filename
	outputPath := output
	if outputPath == "" {
		ext := ".csv"
		if format == "txt" {
			ext = ".txt"
		}
		outputPath = sanitizeFilename(sheetName) + ext
	}

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("unable to create output file: %v", err)
	}
	defer outFile.Close()

	// Determine separator
	separator := ','
	if format == "txt" {
		separator = '\t'
	}

	// Write to CSV/TXT
	writer := csv.NewWriter(outFile)
	writer.Comma = separator
	defer writer.Flush()

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("unable to write row: %v", err)
		}
	}

	fmt.Printf("Successfully exported sheet '%s' to: %s\n", sheetName, outputPath)
	return nil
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
