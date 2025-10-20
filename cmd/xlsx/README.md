# xlsx

A command-line tool to list and export sheets from XLSX files.

## Features

- List all sheets in an XLSX file
- Export individual sheets to CSV or tab-separated TXT format
- Automatic filename generation from sheet name
- Custom output path support

## Building

```bash
go build -o xlsx xlsx.go
```

## Usage

### List Sheets

List all sheets in an XLSX file:

```bash
./xlsx list --file data.xlsx
```

Output:
```
Sheets in 'data.xlsx':
1. Sales Data
2. Inventory
3. Summary
```

### Export Sheet

Export a specific sheet to CSV (default):

```bash
./xlsx export --file data.xlsx --sheet "Sales Data"
```

Export a sheet to tab-separated TXT:

```bash
./xlsx export --file data.xlsx --sheet "Sales Data" --format txt
```

Export with custom output filename:

```bash
./xlsx export --file data.xlsx --sheet "Sales Data" --output sales.csv
```

## Command Reference

### list

```bash
xlsx list --file <FILE>
```

**Flags:**
- `--file`: Path to the XLSX file (required)

### export

```bash
xlsx export --file <FILE> --sheet <SHEET_NAME> [--output <FILE>] [--format <FORMAT>]
```

**Flags:**
- `--file`: Path to the XLSX file (required)
- `--sheet`: Name of the sheet to export (required)
- `--output`: Output file path (optional, defaults to sheet name)
- `--format`: Export format - `csv` or `txt` (default: csv)

## Examples

### List all sheets
```bash
./xlsx list --file report.xlsx
```

### Export first sheet to CSV
```bash
./xlsx export --file report.xlsx --sheet "Sheet1"
```

### Export specific sheet with custom name
```bash
./xlsx export --file report.xlsx --sheet "Q1 Results" --output q1.csv
```

### Export as tab-separated text
```bash
./xlsx export --file report.xlsx --sheet "Data" --format txt --output data.txt
```

## Dependencies

This tool uses the [excelize](https://github.com/xuri/excelize) library for reading XLSX files.

## License

MIT
