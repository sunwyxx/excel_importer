package postgres

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func ReadColumnNames(ctx context.Context, conn *pgx.Conn, schema, table string)([]string, error){
	const query = `
		SELECT column_name
		FROM information_schema.columns
        WHERE table_schema = $1 AND table_name = $2
        ORDER BY ordinal_position
    `
	rows, err := conn.Query(ctx, query, schema, table)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var names []string
    for rows.Next() {
        var name string
        if err := rows.Scan(&name); err != nil {
            return nil, err
        }
        names = append(names, name)
    }

    return names, rows.Err()
}