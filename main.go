package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"spotlight/pkg/llm"
	"spotlight/pkg/parser"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
)

func main() {
	workbookPath := os.Args[1]
	if workbookPath == "" {
		fmt.Printf("You must provide a workbook path")
		os.Exit(-1)
	}

	workbookParser, err := parser.NewParser(workbookPath)
	if err != nil {
		log.Printf("Unable to instantiate a new parser %s", err)
		os.Exit(-1)
	}

	sheets := workbookParser.GetSheets()
	sheetsDetail := []parser.SheetInfo{}
	for _, sheet := range sheets {
		sheetInfo, err := workbookParser.GetSheetDetails(sheet)
		if err != nil {
			log.Printf("Unable to get sheet information for sheet %s %s", sheet, err)
			os.Exit(-1)
		}

		sheetsDetail = append(sheetsDetail, *sheetInfo)
	}

	prompt := llm.HydratePrompt(sheetsDetail, workbookPath)

	ctx := context.Background()
	llm, err := anthropic.New(anthropic.WithModel("claude-opus-4-6"))
	if err != nil {
		log.Printf("Unable to get model %s", err)
		os.Exit(-1)
	}

	completion, err := llms.GenerateFromSinglePrompt(ctx, llm, prompt)
	if err != nil {
		log.Printf("Error in summarisation %s", err)
		os.Exit(-1)
	}
	fmt.Println(completion)
}
