package books

import "fmt"

type Book struct {
	Title  string
	Author string
	Copies int
}

func (b Book) String() string {
	return fmt.Sprintf("%v by %v (copies: %v)",
		b.Title, b.Author, b.Copies)
}

// func BookToString(book Book) string {
// 	return fmt.Sprintf("%v by %v (copies: %v)",
// 		book.Title, book.Author, book.Copies)
// }
