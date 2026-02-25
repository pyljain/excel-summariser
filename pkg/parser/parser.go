package parser

import (
	"github.com/xuri/excelize/v2"
)

type Parser struct {
	fileRef *excelize.File
}

func NewParser(path string) (*Parser, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}

	return &Parser{
		fileRef: f,
	}, nil
}
