package main

import (
	"books"
	"fmt"
)

type Book struct {
	Title  string
	Author string
	Copies int
}

func main() {
	book := books.Book{
		Title:  "Engineering in Plain Sight",
		Author: "Grady Hillhouse",
		Copies: 2,
	}
	fmt.Println(book.String())
}
