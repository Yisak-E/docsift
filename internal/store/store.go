package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")

	if err != nil {
		return nil, err
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS files( id INTEGER PRIMARY KEY, path TEXT NOT NULL UNIQUE,  size INTEGER, modified INTEGER) ")
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func AddFile(db *sql.DB, path string, size int64, modified int64) error {
	_, err := db.Exec("INSERT INTO files (path, size, modified) VALUES (?, ?, ?)", path, size, modified)
	return err
}

func CountFiles(db *sql.DB) (int64, error) {
	var count int64
	err := db.QueryRow("SELECT count(*) FROM files").Scan(&count)
	return count, err
}
