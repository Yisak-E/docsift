package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type FileRecord struct {
	name string
	size int64
}

func main() {
	files := []FileRecord{
		{name: "notes.txt", size: 1100},
		{name: "cat_photo.png", size: 45000},
		{name: "readMe.md", size: 1200},
		{name: "setup.md", size: 2250},
	}
	counts := map[string]int{}

	for _, file := range files {
		counts[filepath.Ext(file.name)]++
	}

	for ext, count := range counts {
		fmt.Printf("%s: %d\n", ext, count)
	}

}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
