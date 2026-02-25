# spotlight

A CLI tool that generates rich AI-powered summaries of Excel workbooks using Claude.

## What it does

Given an Excel file, spotlight:
1. Reads all sheets in the workbook (up to 50 rows per sheet, plus any cell comments)
2. Sends the extracted data to Claude (`claude-opus-4-6`) via the Anthropic API
3. Prints a detailed summary including keywords useful for identifying and searching the workbook

## Prerequisites

- Go 1.25+
- An Anthropic API key set as `ANTHROPIC_API_KEY` in your environment

## Installation

```bash
git clone <repo-url>
cd spotlight
go build -o spotlight .
```

## Usage

```bash
./spotlight path/to/workbook.xlsx
```

The summary is printed to stdout.

## Example

```bash
export ANTHROPIC_API_KEY=your_api_key_here
./spotlight CFI-DCF-Model-Template-Updated.xlsx
```

## Project structure

```
.
├── main.go               # Entry point — parses args, orchestrates flow
├── pkg/
│   ├── parser/
│   │   ├── parser.go     # Opens Excel files via excelize
│   │   └── sheets.go     # Extracts rows and comments from each sheet
│   └── llm/
│       └── prompt.go     # Builds the prompt sent to Claude
```

## Dependencies

- [`excelize`](https://github.com/xuri/excelize) — Excel file parsing
- [`langchaingo`](https://github.com/tmc/langchaingo) — Anthropic API client
