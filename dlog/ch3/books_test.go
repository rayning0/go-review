package books_test

import (
	"books"
	"testing"
)

// Because Go passes everything by value (makes a full copy), passing testing.T
// without * would give your test function an isolated clone of the test state,
// so any failure you report would be thrown away when the function finishes.

// Whenever a function must modify a struct passed into it (or that struct shouldn't be copied,
// like testing.T, sync.Mutex, or os.File), Go uses a pointer (*Type).
// When a function only needs to read small data without changing the caller's version,
// Go passes a plain value (Type).
func TestBookToString(t *testing.T) {
	book := books.Book{
		Title:  "Sea Room",
		Author: "Adam Nicolson",
		Copies: 2,
	}
	want := "Sea Room by Adam Nicolson (copies: 2)"
	got := book.String()
	if got != want {
		t.Fatalf("want %q, got %q", want, got)
	}
}
