package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	entries, err := os.ReadDir("testdata")
	if err != nil {
		log.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		path := filepath.Join("testdata", e.Name())

		fmt.Println(e.Name())
		if err := searchFile(path, "go"); err != nil {
			log.Println(err)
			return
		}
	}

}

func searchFile(path, term string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	count := 0
	for scanner.Scan() {
		count++
		line := strings.ToLower(scanner.Text())
		if strings.Contains(line, strings.ToLower(term)) {
			fmt.Printf("%d: %s\n", count, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
