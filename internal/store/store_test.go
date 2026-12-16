package store

import (
	"path/filepath"
	"testing"
)

func TestOpenDb(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
}

func TestAddFile(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = AddFile(db, "a.txt", 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = AddFile(db, "b.txt", 3, 0)
	if err != nil {
		t.Fatal(err)
	}

}

func TestCountFiles(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	err = AddFile(db, "a.txt", 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = AddFile(db, "b.txt", 3, 0)
	if err != nil {
		t.Fatal(err)
	}

	count, err := CountFiles(db)
	var want int64 = 2
	if err != nil {
		t.Fatal(err)
	}

	if count != want {
		t.Errorf("expected %d files, got %d", want, count)
	}

}

func TestAddFileDublicate(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = AddFile(db, "c.txt", 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = AddFile(db, "c.txt", 3, 0)
	if err == nil {
		t.Fatal("Duplicate should have failed")
	}
}
