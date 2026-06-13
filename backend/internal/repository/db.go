package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type DB struct {
	*sql.DB
}

func New(databaseURL string) (*DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	return &DB{db}, nil
}

func (db *DB) RunMigrations(path string) error {
	content, err := readFile(path)
	if err != nil {
		return err
	}
	_, err = db.Exec(string(content))
	return err
}

func readFile(path string) ([]byte, error) {
	return osReadFile(path)
}
