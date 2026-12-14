package main

import (
	"fmt"
	"os"
	"strings"
)

type FileRecord struct {
	name string
	size int64
}

func main() {
	pathname := "testdata/hllo.txt"
	file, err := os.ReadFile(pathname)

	if err != nil {
		fmt.Println("could not read file:", err)
		return
	}

	fmt.Println(string(file))

}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
