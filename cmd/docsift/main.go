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

	var wg sync.WaitGroup

	for _, path := range paths {
		wg.Go(func() {
			if err := search.SearchFile(path, *term); err != nil {
				fmt.Println(err)
			}
		})
	}
	wg.Wait()

}
