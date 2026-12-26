package xlsx

import (
	"github.com/xuri/excelize/v2"
	"fmt"
)

func ReadRows(path, sheet string) (string, [][]string, error) {
	book, err := excelize.OpenFile(path)
	if err != nil {
		return "", nil, err
	}
	defer book.Close()
	if sheet == "" {
		sheets := book.GetSheetList()
		if len(sheets) == 0 {
			return "", nil, fmt.Errorf("в книге нет листов")
		}
		if len(sheets) > 1 {
			return "", nil, fmt.Errorf("укажите на экспортируемый лист")
		}

		sheet = sheets[0]
	}
	rows, err := book.GetRows(sheet)
	if err != nil {
		return "",nil, err
	}

	return sheet, rows, nil
}