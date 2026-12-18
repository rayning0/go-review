//go:build ignore

package main

import (
	"fmt"
	"strings"
)

// 1. strings.Split() slices a string around exact separator you specify (keeping empty strings for consecutive or leading/trailing separators)

// csv := "apple,,banana,"
// parts := strings.Split(csv, ",")
// // Output: []string{"apple", "", "banana", ""} (len: 4)
// fmt.Printf("%#v (len: %d)\n", parts, len(parts))

// 2. strings.Fields() splits around any run of >= 1 whitespace characters and drops all empty results.

// messy := "  apple   \t  banana\ncherry  "
// words := strings.Fields(messy)
// // Output: []string{"apple", "banana", "cherry"} (len: 3)
// fmt.Printf("%#v (len: %d)\n", words, len(words))

// Feature		strings.Split(s, sep)						strings.Fields(s)
// Delimiter	Exact substring sep (e.g., ",", " ", "::")	Any Unicode whitespace (' ', '\t', '\n', '\r', etc.)

func main() {
	text := "let's count some words!"
	words := strings.Fields(text)
	// words := strings.Split(text, " ")
	fmt.Println("Found", len(words), "words")
}

// func main() {
// 	text := "let's count some words!"
// 	var numSpaces int

// 	// Look at text 1 byte at a time
// for i := 0; i < len(text); i++ {
// 	if text[i] == ' ' {
// 		numSpaces++
// 	}
// }
// 	fmt.Println("Found", numSpaces+1, "words")
// }

// func main() {
// 	const defaultServer = "localhost"
// 	// getConfigValue returns false if the named value does not exist
// 	serverAddress, found := "", false
// 	if !found {
// 		// if use "serverAddress := defaultServer" inside if block,
// 		// Go creates a new, separate serverAddress variable that only lives inside if block.
// 		// This causes "shadowing," meaning the new serverAddress only exists INSIDE if block!
// 		// The outer serverAddress would then stay empty.
// 		serverAddress = defaultServer
// 		fmt.Println("default server set:", serverAddress)
// 	}
// 	fmt.Println("connecting to server:", serverAddress)
// }
