package xlsx

import "github.com/xuri/excelize/v2"

func ReadRows(path, sheet string) ([][]string, error) {
	book, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}

	rows, readErr := book.GetRows(sheet)
	if readErr != nil {
		return nil, readErr
	}

	closeErr := book.Close()
	if closeErr != nil {
		return nil, closeErr
	}
	return rows, nil
}