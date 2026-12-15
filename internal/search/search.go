package search

import (
	"bufio"
	"os"
	"strings"
)

type Match struct {
	Path string
	Line int
	Text string
}

func SearchFile(path, term string) ([]Match, error) {
	matches := []Match{}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	count := 0
	term = strings.TrimSpace(term)
	for scanner.Scan() {
		count++

		if strings.Contains(strings.ToLower(scanner.Text()), term) {
			matches = append(matches, Match{Path: path, Line: count, Text: scanner.Text()})
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return matches, nil
}
