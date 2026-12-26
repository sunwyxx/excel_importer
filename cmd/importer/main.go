package main

import (
	"fmt"
	"os"
	"example.com/excel-importer/internal/xlsx"
	"context"
	"slices"
	"strings"
	"example.com/excel-importer/internal/postgres"
	"github.com/jackc/pgx/v5"
)

func main() {
	if len(os.Args) != 4 && len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Укажи ./cmd/importer книга.xlsx лист таблица")
		os.Exit(1)
	}
	path := os.Args[1]
	var sheet, table string
	if len(os.Args) != 2 {
		sheet, table = os.Args[2], os.Args[3]
	}

	sheetName, rows, err := xlsx.ReadRows(path, sheet)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения Excel: ", err)
		os.Exit(1)
	}
	if len(rows) < 2 {
		fmt.Fprintln(os.Stderr, "Лист Excel пуст")
		os.Exit(1)
	}
	if table == "" {
		table = sheetName
	}
	const schema = "public"
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))

	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка подключения к PostgreSQL: ", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)
	dbColumns, err := postgres.ReadColumnNames(ctx, conn, schema, table)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка чтения столбцов: ", err)
		os.Exit(1)
	}
	if len(dbColumns) == 0 {
		fmt.Fprintln(os.Stderr, "В PostgreSQL не найдеы столбцы")
		os.Exit(1)
	}

	excelHeaders := rows[0]
	for i, header := range excelHeaders {
		excelHeaders[i] = strings.TrimSpace(header)
	}
	excelCopy := slices.Clone(excelHeaders)
	dbCopy := slices.Clone(dbColumns)

	slices.Sort(excelCopy)
	slices.Sort(dbCopy)

	if !slices.Equal(excelCopy, dbCopy) {
		fmt.Fprintf(os.Stderr, "Заголовки не совпали")
		os.Exit(1)
	}

	if err := postgres.InsertRows(ctx, excelHeaders, conn, schema, table, rows[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "импорт: %v", err)
		os.Exit(1)
	}
	fmt.Println("успешно")
}