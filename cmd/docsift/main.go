package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/Yisak-E/docsift/internal/scanner"
	"github.com/Yisak-E/docsift/internal/search"
)

type fileResult struct {
	matches []search.Match
	err     error
}

func main() {
	start := time.Now()
	root := flag.String("root", ".", "folder to search for")
	term := flag.String("term", "", "file to search for")
	workers := flag.Int("workers", runtime.NumCPU(), "number of parallel searches")
	flag.Parse()
	fmt.Printf("root: %s\n", *root)

	if *term == "" {
		flag.Usage()
		os.Exit(2)
	}

	if *workers <= 0 {
		fmt.Println("-workers must be at least 1")
		os.Exit(2)
	}

	var wg sync.WaitGroup

	results := make(chan fileResult)
	jobs := make(chan string)

	paths, err := scanner.FindFiles(*root)
	if err != nil {
		log.Fatal(err)
	}

	for range *workers {
		wg.Go(func() {
			for path := range jobs {
				listPath, err := search.SearchFile(path, *term)
				results <- fileResult{listPath, err}
			}
		})
	}

	go func() {
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	count := 0
	for r := range results {
		if r.err != nil {
			fmt.Printf("%s\n", r.err)
		}

		for _, m := range r.matches {
			count++
			fmt.Printf("%s:%d: %s \n", m.Path, m.Line, m.Text)
		}
	}

	fmt.Printf("searched %d files, %d matches in %s\n", len(paths), count, time.Since(start))

}
