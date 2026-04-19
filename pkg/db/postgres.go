package db

import (
	"database/sql"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

// TODO: create struct DB sql.db

// TODO: func NewDB(conf Config) (*DB, error) init migrations, create conections

// TODO: interface, methods for struct db

type Database struct {
	db *sqlx.DB
}

type DatabaseConfig struct {
	DSN            string
	MigrationsPath string
}

func New(cfg DatabaseConfig, logger *zap.SugaredLogger) (*Database, error) {
	db, err := sqlx.Open("postgres", cfg.DSN)
	if err != nil {
		logger.Errorw("db: failed to open connection", "error", err)
		return nil, err
	}

	if err := db.Ping(); err != nil {
		logger.Errorw("db: failed to ping db", "error", err)
		return nil, err
	}

	if err := goose.SetDialect("postgres"); err != nil {
		logger.Errorw("db: goose dialect %w", "error", err)
		return nil, err
	}

	if err := goose.Up(db.DB, cfg.MigrationsPath); err != nil {
		logger.Errorw("db: goose up %w", "error", err)
		return nil, err
	}

	return &Database{db: db}, nil
}

func (d *Database) Begin() (*sql.Tx, error) {
	return d.db.Begin()
}

func (d *Database) Exec(query string, args ...any) (sql.Result, error) {
	return d.db.Exec(query, args...)
}

func (d *Database) Query(query string, args ...any) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

func (d *Database) QueryRow(query string, args ...any) *sql.Row {
	return d.db.QueryRow(query, args...)
}

func (d *Database) Get(dest any, query string, args ...any) error {
	return d.db.Get(dest, query, args...)
}

func (d *Database) Select(dest any, query string, args ...any) error {
	return d.db.Select(dest, query, args...)
}

func (d *Database) Close() error {
	return d.db.Close()
}
