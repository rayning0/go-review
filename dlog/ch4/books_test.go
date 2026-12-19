package books_test

import (
	"books"
	"slices"
	"testing"
)

func TestGetAllBooks(t *testing.T) {
	t.Parallel()
	want := []books.Book{
		{
			Title:  "In the Company of Cheerful Ladies",
			Author: "Alexander McCall Smith",
			Copies: 1,
			ID:     "iccl",
		},
		{
			Title:  "White Heat",
			Author: "Dominic Sandbrook",
			Copies: 2,
			ID:     "wh",
		},
	}
	got := books.GetAllBooks()

	if !slices.Equal(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBook(t *testing.T) {
	t.Parallel()

	want := books.Book{
		ID:     "wh",
		Title:  "White Heat",
		Author: "Dominic Sandbrook",
		Copies: 2,
	}

	got, ok := books.GetBook("wh")
	if !ok {
		t.Fatalf("Book not found")
	}

	if want != got {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func TestGetBookFalse(t *testing.T) {
	t.Parallel()
	_, ok := books.GetBook("wrong ID")
	if ok {
		t.Fatal("We want false for wrong ID. Instead, got true.")
	}
}
