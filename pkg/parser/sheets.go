package parser

import (
	"log"
)

func (p *Parser) GetSheets() []string {
	return p.fileRef.GetSheetList()
}

func (p *Parser) GetSheetDetails(name string) (*SheetInfo, error) {
	rows := [][]string{}
	sheetInfo := SheetInfo{
		Name: name,
	}

	excelizeRows, err := p.fileRef.Rows(name)
	if err != nil {
		return nil, err
	}

	counter := 0
	for excelizeRows.Next() {
		if counter > 50 {
			break
		}

		cols, err := excelizeRows.Columns()
		if err != nil {
			log.Printf("Unable to process current Excelize row %s", err)
			continue
		}

		rows = append(rows, cols)
		counter++
	}

	sheetInfo.Rows = rows

	execelizeComments, err := p.fileRef.GetComments(name)
	if err != nil {
		return nil, err
	}

	comments := []string{}
	for _, c := range execelizeComments {
		comments = append(comments, c.Text)
	}

	sheetInfo.Comments = comments

	return &sheetInfo, nil
}

type SheetInfo struct {
	Rows     [][]string
	Comments []string
	Name     string
}
