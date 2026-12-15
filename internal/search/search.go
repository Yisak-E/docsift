package search

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func SearchFile(path, term string) error {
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
			fmt.Printf("%s :%d: %s\n", path, count, scanner.Text())
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}
