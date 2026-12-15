package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Yisak-E/docsift/internal/scanner"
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

	paths, err := scanner.FindFiles(*root)
	if err != nil {
		log.Fatal(err)
	}

	for _, path := range paths {

		listPath, err := search.SearchFile(path, *term)
		if err != nil {
			log.Println(err)
			continue
		}
		for _, match := range listPath {
			fmt.Printf("%s:%d: %s\n", match.Path, match.Line, match.Text)
		}
	}

}
