// Package db предоставляет подключение к PostgreSQL и хелперы миграций.
package db

import "database/sql"

type DB interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row

	Get(dest any, query string, args ...any) error
	Select(dest any, query string, args ...any) error

	Begin() (*sql.Tx, error)
	Close() error
}
