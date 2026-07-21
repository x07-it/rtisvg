package rtisvg

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type queryResult struct {
	columnNames []string
	rows        [][]any
}

func runQuery(ctx context.Context, db *sql.DB, req Request, limits Limits) (result queryResult, err error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return result, fmt.Errorf("rtisvg: acquire SQL connection: %w", err)
	}
	defer conn.Close()

	var restoreQueryOnly func() error
	if !req.DisableQueryOnly {
		restoreQueryOnly, err = enableQueryOnly(ctx, conn)
		if err != nil {
			return result, err
		}
		defer func() {
			if restoreErr := restoreQueryOnly(); restoreErr != nil && err == nil {
				err = restoreErr
			}
		}()
	}

	rows, err := conn.QueryContext(ctx, req.Query, req.Args...)
	if err != nil {
		return result, fmt.Errorf("rtisvg: execute query: %w", err)
	}
	defer rows.Close()

	result.columnNames, err = rows.Columns()
	if err != nil {
		return result, fmt.Errorf("rtisvg: read query columns: %w", err)
	}
	if len(result.columnNames) == 0 {
		return result, fmt.Errorf("%w: query returned no columns", ErrInvalidColumns)
	}

	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if limits.MaxRows >= 0 && len(result.rows) >= limits.MaxRows {
			return result, fmt.Errorf("%w: query returned more than %d rows", ErrLimitExceeded, limits.MaxRows)
		}

		values := make([]any, len(result.columnNames))
		dest := make([]any, len(values))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return result, fmt.Errorf("rtisvg: scan row %d: %w", len(result.rows)+1, err)
		}
		result.rows = append(result.rows, values)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("rtisvg: iterate query rows: %w", err)
	}
	return result, nil
}

func enableQueryOnly(ctx context.Context, conn *sql.Conn) (func() error, error) {
	var previous int
	if err := conn.QueryRowContext(ctx, "PRAGMA query_only").Scan(&previous); err != nil {
		return nil, fmt.Errorf("rtisvg: read PRAGMA query_only: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA query_only = ON"); err != nil {
		return nil, fmt.Errorf("rtisvg: enable PRAGMA query_only: %w", err)
	}

	return func() error {
		value := "OFF"
		if previous != 0 {
			value = "ON"
		}
		restoreCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if _, err := conn.ExecContext(restoreCtx, "PRAGMA query_only = "+value); err != nil {
			return fmt.Errorf("rtisvg: restore PRAGMA query_only: %w", err)
		}
		return nil
	}, nil
}
