package main

import (
	"fmt"
	"os"
	"example.com/excel-importer/internal/xlsx"
	"context"
	"slices"
	"example.com/excel-importer/internal/postgres"
	"github.com/jackc/pgx/v5"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Укажи путь к файлу .xlsx")
        os.Exit(1)
    }
	rows, err := xlsx.ReadRows(os.Args[1], "clients")
    if err != nil {
        fmt.Fprintln(os.Stderr, "Ошибка чтения Excel: ", err)
        os.Exit(1)
    }
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "Лист Excel пуст")
    os.Exit(1)
}

ctx := context.Background()
conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
if err != nil {
    fmt.Fprintln(os.Stderr, "Ошибка подключения к PostgreSQL: ", err)
    os.Exit(1)
}

dbColumns, err := postgres.ReadColumnNames(ctx, conn, "public", "clients")
conn.Close(ctx)
if err != nil {
    fmt.Fprintln(os.Stderr, "Ошибка чтения столбцов: ", err)
    os.Exit(1)
}
if len(dbColumns) == 0 {
    fmt.Fprintln(os.Stderr, "В PostgreSQL не найдеы столбцы public.clients")
    os.Exit(1)
}

excelHeaders := rows[0]
if !slices.Equal(excelHeaders, dbColumns) {
    fmt.Fprintf(os.Stderr, "Заголовки не совпали.\nExcel: %v\nБД:    %v\n", excelHeaders, dbColumns)
    os.Exit(1)
}

fmt.Println("Заголовки совпали")
}