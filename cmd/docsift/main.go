package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/Yisak-E/docsift/internal/scanner"
	"github.com/Yisak-E/docsift/internal/search"
)

type fileResult struct {
	matches []search.Match
	err     error
}

func main() {
	root := flag.String("root", ".", "folder to search for")
	term := flag.String("term", "", "file to search for")
	flag.Parse()
	fmt.Printf("root: %s\n", *root)

	if *term == "" {
		flag.Usage()
		os.Exit(2)
	}

	var wg sync.WaitGroup

	results := make(chan fileResult)

	paths, err := scanner.FindFiles(*root)
	if err != nil {
		log.Fatal(err)
	}

	for _, path := range paths {

		wg.Go(func() {
			listPath, err := search.SearchFile(path, *term)

			if err != nil {
				results <- fileResult{err: err}
			}
			results <- fileResult{matches: listPath}
		})

	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			fmt.Printf("%s\n", r.err)
		}
		for _, m := range r.matches {
			fmt.Printf("%s:%d: %s \n", m.Path, m.Line, m.Text)
		}
	}

}
