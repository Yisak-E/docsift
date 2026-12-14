package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type FileRecord struct {
	name string
	size int64
}

func main() {
	pathname := "testdata/hello.txt"
	f, err := os.Open(pathname)

	if err != nil {
		fmt.Println("Error occured: ", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	index := 0
	for scanner.Scan() {
		index++
		line := scanner.Text()
		if strings.Contains(line, "go") {
			fmt.Printf("%d: %s\n", index, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("error while reading:", err)
	}

}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
