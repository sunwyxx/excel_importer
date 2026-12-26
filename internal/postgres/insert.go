package postgres



import (
	"context"
	"fmt"
	"strings"
	"github.com/jackc/pgx/v5"
)

func InsertRows (ctx context.Context, columns []string, conn *pgx.Conn,  schema, table string, rows [][]string) error {
	names := make([]string, len(columns))
	placeholders := make([]string, len(columns))
	for i, column := range columns {
		names[i] = pgx.Identifier{column}.Sanitize()
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	target := pgx.Identifier{schema, table}.Sanitize()
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES(%s)", target,
		strings.Join(names, ", "), strings.Join(placeholders, ", "))
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		for i, row := range rows {
			if len(row) > len(columns) {
				return fmt.Errorf("строка Excel %d: есть лишние ячейки", i+2)
			}

			values := make([]any, len(columns)+1)
			values[0] = pgx.QueryExecModeExec
			for j, value := range row {
				if strings.TrimSpace(value) != "" {
					values[j+1] = value
				}
			}

			if _, err := tx.Exec(ctx, query, values...); err != nil {
				return fmt.Errorf("строка Excel %d: %w", i+2, err)
			}
		}

		return nil
	})
}