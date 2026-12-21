package main

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
)

type postgresDB struct {
	*sql.DB
}

type postgresTx struct {
	*sql.Tx
}

func (db *postgresDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	query, args = bindPostgresArgs(query, args)
	return db.DB.ExecContext(ctx, query, args...)
}

func (db *postgresDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	query, args = bindPostgresArgs(query, args)
	return db.DB.QueryContext(ctx, query, args...)
}

func (db *postgresDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	query, args = bindPostgresArgs(query, args)
	return db.DB.QueryRowContext(ctx, query, args...)
}

func (db *postgresDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (*postgresTx, error) {
	tx, err := db.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &postgresTx{Tx: tx}, nil
}

func (tx *postgresTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	query, args = bindPostgresArgs(query, args)
	return tx.Tx.ExecContext(ctx, query, args...)
}

func (tx *postgresTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	query, args = bindPostgresArgs(query, args)
	return tx.Tx.QueryContext(ctx, query, args...)
}

func (tx *postgresTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	query, args = bindPostgresArgs(query, args)
	return tx.Tx.QueryRowContext(ctx, query, args...)
}

func bindPostgresArgs(query string, args []any) (string, []any) {
	values := make(map[string]any, len(args))
	for _, arg := range args {
		if named, ok := arg.(sql.NamedArg); ok {
			values[named.Name] = named.Value
		}
	}
	bound := make([]any, 0, len(args))
	indices := make(map[string]int, len(args))
	var output strings.Builder
	output.Grow(len(query))
	for i := 0; i < len(query); {
		if query[i] == '\'' {
			start := i
			i++
			for i < len(query) {
				if query[i] == '\'' {
					i++
					if i < len(query) && query[i] == '\'' {
						i++
						continue
					}
					break
				}
				i++
			}
			output.WriteString(query[start:i])
			continue
		}
		if query[i] == '@' && i+1 < len(query) && isParameterStart(query[i+1]) {
			start := i + 1
			i = start + 1
			for i < len(query) && isParameterPart(query[i]) {
				i++
			}
			name := query[start:i]
			index, ok := indices[name]
			if !ok {
				value, exists := values[name]
				if !exists {
					output.WriteByte('@')
					output.WriteString(name)
					continue
				}
				bound = append(bound, value)
				index = len(bound)
				indices[name] = index
			}
			output.WriteByte('$')
			output.WriteString(strconv.Itoa(index))
			continue
		}
		output.WriteByte(query[i])
		i++
	}
	return output.String(), bound
}

func isParameterStart(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

func isParameterPart(value byte) bool {
	return isParameterStart(value) || value >= '0' && value <= '9'
}
