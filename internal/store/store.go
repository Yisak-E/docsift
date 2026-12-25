package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

type File struct {
	Path     string
	Size     int64
	Modified int64
}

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

func UpsertFile(db *sql.DB, path string, size int64, modified int64) error {
	query := `
        INSERT INTO files (path, size, modified)
        VALUES (?, ?, ?)
        ON CONFLICT(path) DO UPDATE SET
            size = excluded.size,
            modified = excluded.modified
    `

	_, err := db.Exec(query, path, size, modified)
	if err != nil {
		return err
	}

	return nil
}

func FindFile(db *sql.DB, path string) (File, error) {
	var details File
	err := db.QueryRow("SELECT path, size, modified FROM files WHERE path = ?", path).Scan(&details.Path, &details.Size, &details.Modified)
	if err != nil {
		return File{}, err
	}
	return details, nil
}
