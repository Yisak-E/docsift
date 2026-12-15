package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// custom packages
import (
	"github.com/Yisak-E/docsift/internal/search"
)

func main() {
	root := flag.String("root", ".", "folder to search for")
	term := flag.String("term", "", "file to search for")
	flag.Parse()
	fmt.Printf("root: %s\n", *root)

	if *term == "" {
		flag.Usage()
		os.Exit(2)
	}

	err := filepath.WalkDir(*root, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			log.Print(err)
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		if err := search.SearchFile(path, *term); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		panic(err)
	}

}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
