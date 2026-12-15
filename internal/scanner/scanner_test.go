package scanner

import (
	"strings"
	"testing"
)

func TestFindFiles(t *testing.T) {
	want := 3
	paths, err := FindFiles("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 {
		t.Errorf("Expected %d files, got %d: %v", want, len(paths), paths)
	}
	for _, path := range paths {
		if strings.Contains(path, ".git") {
			t.Errorf("Found .git in %s", path)
		}
	}
}

func TestFindFilesMissingRoot(t *testing.T) {
	paths, err := FindFiles("tessdata")
	if err == nil {
		t.Fatal("expected an error for a missing root, got nil")
	}
	if len(paths) != 0 {
		t.Errorf("Expected 0 files, got %d: %v", len(paths), paths)
	}
}
