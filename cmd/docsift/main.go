package main

import (
	"fmt"
	"strings"
)

func main() {
	//root := "notes"
	//maxResults := 20
	//var caseSensitive bool

	//if maxResults > 50 {
	//	fmt.Println("maxResults is too large")
	//} else {
	//	fmt.Println("ok")
	//}
	//
	//if caseSensitive {
	//	fmt.Println("matching exact case")
	//} else {
	//	fmt.Println("ignoring case")
	//}

	names := []string{"notes.md", "photo.jpg",
		"todo.txt", "setup.exe", "readme.md", "README.MD"}
	for _, name := range names {
		fmt.Println(name)
	}
	fmt.Println("Printing the md files")

	for _, name := range names {
		if isMarkdownFile(name) {
			fmt.Println(name)
		}
	}
	//fmt.Println(root, maxResults, caseSensitive)
}

func isMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}

// 1. get root/parent directory name or path( this serve as a point to start scanning

// 2. get the file name , exact file name. tag ( for multiple files), partial name of the file(s)

// third level check the searching text/term within the contents of the selected word with the help of llm
