package llm

import (
	"fmt"
	"path/filepath"
	"spotlight/pkg/parser"
	"strings"
)

func HydratePrompt(details []parser.SheetInfo, workbookPath string) string {
	sb := strings.Builder{}

	sb.WriteString(`You are an expert analyst tasked with creating a very rich summary for a workbook. 
						You will be given a snapshot of every sheet in the workbook, including a sample of 50 rows per sheet, comments in the sheet
						 and the name of the sheet. The summary should also include keywords that can be used to identify / search for the workbook based on the nature of the contents.\n\n`)

	sb.WriteString(fmt.Sprintf("Filename: %s\n", filepath.Base(workbookPath)))

	for i, sheetInfo := range details {
		sb.WriteString(fmt.Sprintf("Sheet %d: %s\n-------\n", i+1, sheetInfo.Name))
		sb.WriteString("Rows:\n--------\n")
		for _, row := range sheetInfo.Rows {
			sb.WriteString(strings.Join(row, "\t"))
		}
		sb.WriteString("\nComments:\n--------\n")
		for _, comment := range sheetInfo.Comments {
			sb.WriteString(comment)
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}
