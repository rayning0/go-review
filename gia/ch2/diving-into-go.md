# Chapter 2 — Diving into Go

*Go in Action, Second Edition*. Page references use the book’s printed numbering (pp. 13–42). The chapter builds a word counter in stages, using each change to introduce just enough Go to solve the next problem.

## 2.1 Goal: A program to count words · p. 14

- Build a Go version of the word-counting part of `wc`. Start with a hard-coded string, then accept filenames and process them one at a time.

## 2.2 What you need first · pp. 14–15

### 2.2.1 A code editor · p. 14

- Use any editor you’re comfortable with. Go support can add completion, formatting, and documentation, and the chapter uses the command-line tools directly.

### 2.2.2 Git · pp. 14–15

- Git tracks changes to source code. The Go toolchain can also use it to fetch dependencies directly from Git repositories.

### 2.2.3 The Go toolchain · p. 15

- The Go distribution includes the compiler, standard library, and commands for building and testing programs.

### 2.2.4 Terminal access · p. 15

- Use a standalone or editor-integrated terminal to run commands from the project directory.

## 2.3 Creating your project root · pp. 15–17

- “Setting up a new Go project involves two steps: creating a directory to hold your code, and initializing that directory as a Go module.”

### 2.3.1 Creating a directory · p. 15

- Create a project root called `wordcount`. The book places it inside an optional `gobook` directory.

### 2.3.2 Initializing the project module · pp. 15–17

- Run `go mod init wordcount` inside the project root to create `go.mod`.
  - The `module` directive declares the module’s path, and the `go` directive declares its Go version requirement.
  - The project uses the standard library, so it needs no third-party requirements in `go.mod`.
- **“GOROOT in days of yore” sidebar.** Older Go projects lived in a shared `GOPATH` directory tree. Modules let you put a project wherever you like and track its dependency versions in the project.

Listing 2.1 initializes the module. Listing 2.2 shows the resulting file for the book’s Go version.

```sh
go mod init wordcount
```

```go.mod
module wordcount

go 1.27
```

## 2.4 The first iteration: Counting spaces · pp. 17–24

- The first version counts ASCII spaces and adds one. That works for the book’s sample string, where four words have exactly three separators.

### 2.4.1 Creating main.go · pp. 17–18

- Put the program in `main.go`. It declares `package main`, imports `fmt`, and defines `func main()`.
  - Loop through the bytes of the sample string. Increment `numSpaces` when a byte equals `' '`, then print `numSpaces+1`.

Listing 2.3 is the complete first program. The loop counts separators, and the final line assumes every separator divides two words.

```go
package main

import "fmt"

func main() {
	text := "let's count some words!"
	var numSpaces int

	for i := 0; i < len(text); i++ {
		if text[i] == ' ' {
			numSpaces++
		}
	}
	fmt.Println("Found", numSpaces+1, "words")
}
```

### 2.4.2 Building the program with go build · p. 18

- `go build` compiles the current package and writes an executable for a main package. In the book’s module, the result is `wordcount`. Run it with `./wordcount`.

```console
$ go build
$ ./wordcount
Found 4 words
```

### 2.4.3 Running the program with go run · p. 18

- `go run main.go` compiles and runs the file in one step. Both approaches print `Found 4 words` in the first iteration.

```console
$ go run main.go
Found 4 words
```

### 2.4.4 Formatting your code with gofmt · pp. 18–20

- **Consistent formatting lowers the effort of reading unfamiliar code.**
  - `gofmt -d main.go` shows what the formatter would change. No output means the file already matches.
  - `gofmt -w main.go` applies the changes. Editors can run the formatter on save.

```sh
gofmt -d main.go
gofmt -w main.go
```

### 2.4.5 Package declarations · p. 20

- **Packages are Go’s basic unit of code organization.** A module can contain multiple packages. `package main` identifies an executable package with a `main` function.

### 2.4.6 Import declarations · p. 20

- Imports follow the package declaration and tell Go which packages this source file uses. The first version imports `fmt` for console output.

### 2.4.7 Blocks and scope · pp. 21–22

- `main` is the program’s entry point. It takes no arguments and returns no values. Returning from it ends the program.
- **Blocks determine where names are visible.**
  - A local name is visible after declaration in its block and in nested blocks within its scope.
  - Package-level declarations are visible across the package. Predeclared names like `len` are available through the universe block.

### 2.4.8 Variable declaration · pp. 22–23

- `var numSpaces int` **declares an integer with its zero value,** `0`**.** Other common zero values are `false` for booleans and an empty string for strings.
- `text := "let's count some words!"` **declares and initializes a variable.** Go infers `string` from the value.
  - **Shadowing.** Using `:=` in an inner block can create a separate variable with the same name. Use `=` when you mean to update the existing outer variable.

Listings 2.11 and 2.12 show the two declaration forms inside a function.

```go
var numSpaces int
text := "let's count some words!"
```

In the book’s shadowing example, the first log inside the block can show `localhost` while the connection still uses the empty outer value.

```go
const defaultServer = "localhost"
serverAddress, found := getConfigValue("server")
if !found {
	serverAddress := defaultServer
	fmt.Println("default server set:", serverAddress)
}
fmt.Println("connecting to server:", serverAddress)
```

Change the inner declaration to `serverAddress = defaultServer` to update the outer variable.

### 2.4.9 Comments · p. 23

- `//` starts a line comment. `/* ... */` marks a block comment. Go’s documentation tools read documentation comments from the source.

Listing 2.13 illustrates both comment forms.

```go
// Use hard-coded text to start.
text := "let's count some words!"

/*
A multi-line comment
can span multiple lines for longer
documentation.
*/
```

### 2.4.10 Basic for loops · pp. 23–24

- **Go unifies looping in the** `for` **statement.** In `for i := 0; i < len(text); i++`, initialization runs once, the condition is checked before each iteration, and the post statement increments `i` afterward.
  - Indexing a string with `text[i]` gives a byte. This is enough to check for an ASCII space.

### 2.4.11 Calling functions in other packages · p. 24

- Use `package.Function` to call an exported function, such as `fmt.Println`. A package-level name beginning with an uppercase letter is exported. `Println` separates its arguments with spaces and ends the line.

## 2.5 A better way to split the string · pp. 25–27

- **Counting spaces overcounts when separators repeat or appear at either end.** In the book’s example, adding a leading and trailing space makes four words look like six. Replace the loop with `len(strings.Fields(text))`.

Listing 2.18 replaces the byte-by-byte loop with two operations. `Fields` finds the words, and `len` counts them. Punctuation such as the exclamation mark stays attached to its word.

```go
text := " let's count some words! "
words := strings.Fields(text)
fmt.Println("Found", len(words), "words") // Found 4 words
```

### 2.5.1 Introducing package strings · p. 25

- The `strings` package provides operations for manipulating text. `strings.Fields` splits on runs of Unicode whitespace and returns the nonempty pieces.

### 2.5.2 Using go doc to view package documentation · pp. 25–26

- Use `go doc strings.Fields` for the function’s contract, or `go doc -all strings` for a detailed package listing. Check the standard library for an existing solution before writing it yourself.

```sh
go doc -all strings
go doc strings.Fields
```

### 2.5.3 Multiple imports in an import directive · pp. 26–27

- Use `import (...)` to group imports, with one path per line. Standard-library imports are typically grouped first.

Listing 2.21 puts both packages in one import declaration.

```go
import (
	"fmt"
	"strings"
)
```

### 2.5.4 Slices and len · p. 27

- `strings.Fields` **returns a** `[]string`**, a slice of strings.** `len(words)` counts its elements, and `words[0]` accesses the first one.
  - For a nonempty slice, the last valid index is `len(words)-1`.

## 2.6 Reading from a file · pp. 27–30

- Move input out of the source by reading a text file called `words.txt`.

### 2.6.1 Using the os package to interact with the filesystem · pp. 27–28

- `os.ReadFile(filename)` reads the entire file into memory. The `os` package provides a common API for filesystem operations across platforms.

Listing 2.24 puts the file-reading steps together. The operating system returns raw bytes, so the program converts them before splitting the text.

```go
package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	filename := "words.txt"
	fileContents, err := os.ReadFile(filename)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	words := strings.Fields(string(fileContents))
	fmt.Printf("found %d words", len(words))
}
```

### 2.6.2 Multiple return values · pp. 28–29

- “Many functions in Go return more than one value, which lets a function hand back both a result and additional information, like an error.”
  - `fileContents, err := os.ReadFile(filename)` receives a `[]byte` and an `error`. Returning the error last is a common convention.

The signature in listing 2.25 shows which value goes into each name on the left side of the assignment.

```go
func ReadFile(name string) ([]byte, error)
```

### 2.6.3 Basic error handling and the log package · p. 29

- **Check for an error and handle it before using the result.**
  - If `err != nil`, the example logs it with `log.Println(err)` and exits with `os.Exit(1)`.
  - The default logger writes to standard error with a timestamp. The nonzero exit status signals failure to the caller.

### 2.6.4 Counting the words in the loaded file · pp. 29–30

- Convert the file bytes to text with `string(fileContents)`, split with `strings.Fields`, and count with `len`. `bytes.Fields` can split the byte slice directly.

### 2.6.5 Running the program on a file · p. 30

- With `words.txt` in the working directory, run `go run main.go`. The chapter also tries a missing file to check the error path.

Listing 2.28 checks the success path using a four-word file. For the failure path, run the same program from a working directory without `words.txt`.

```console
$ echo this is four words > words.txt
$ go run main.go
found 4 words
```

## 2.7 Specifying the file · pp. 30–32

- Replace the hard-coded filename with a command-line argument so the same program can read any given text file.

### 2.7.1 Getting program arguments from os.Args · p. 31

- `os.Args` is a slice of strings. Index `0` holds the invocation name, and index `1` holds the first user-supplied argument.

Listing 2.31 replaces the literal filename. Run the length check in the next subsection before this line.

```go
fileContents, err := os.ReadFile(os.Args[1])
```

### 2.7.2 Avoiding a panic by using len · pp. 31–32

- Check `len(os.Args) < 2` before reading `os.Args[1]`. Indexing beyond the slice panics. The chapter reports the missing filename and exits with status `1`.

```
if len(os.Args) < 2 {
  log.Println("need to provide filename!")
  os.Exit(1)
}
```

This way, your program does the right thing if it’s not given the name of a file to read from.

**IMPORTANT: Always check length of any slice with** `len` **before accessing an arbitrary element.**

- A [panic](https://gobyexample.com/panic) in Go means something went unexpectedly wrong. Mostly we use it to fail fast on errors that shouldn’t occur during normal operation, or that we aren’t prepared to handle gracefully.
- In Go, you return an `error` when something expected might fail (like a missing file, bad user input, or a network timeout). You use `panic` only when:
• An invariant is broken (a bug in your own code means the program cannot safely continue).
• Startup setup fails before the app can even run (for example, regexp.MustCompile panics if you hardcode an invalid regex).
• Runtime safety violations occur (Go itself panics when you dereference a nil pointer, divide by zero, or index out of bounds).
- Its closest equivalent in Python is raising an unhandled exception (like `raise RuntimeError(...)` or `assert`).
- However, their cultural role is very different: Python uses exceptions for everyday error handling (`try/except`), while Go reserves panic only for catastrophic failures and returns regular `error` values for normal errors.

### 2.7.3 Running your program with arguments · p. 32

- Build and run `./wordcount words.txt`, or use `go run main.go words.txt`. Compare the result with `wc -w words.txt`.

```console
$ go run main.go words.txt
Found 4 words
$ wc -w words.txt
4 words.txt
```

## 2.8 A more efficient method · pp. 33–39

- `os.ReadFile` **holds the entire file in memory.** A `bufio.Scanner` reads in chunks and delivers one token at a time. It defaults to lines and can be configured to return words.

### 2.8.1 Using go doc to learn more about types · pp. 33–36

- **Use documentation to discover how a type is constructed and used.** `go doc bufio.Scanner` lists the type, constructor, and methods. `go doc -ex bufio.NewScanner` shows example usage.
  - `Scan()` advances to a new token and returns false at EOF or on error.
  - `Text()` returns the latest token as a string.
  - `Err()` reports a scan error after the loop. Normal EOF yields `nil`.

The example in listing 2.38 reads one line at a time from standard input. The loop checks `Scan` before using `Text`, then checks `Err` once scanning stops.

```go
scanner := bufio.NewScanner(os.Stdin)
for scanner.Scan() {
	fmt.Println(scanner.Text())
}
if err := scanner.Err(); err != nil {
	fmt.Fprintln(os.Stderr, "reading standard input:", err)
}
```

### 2.8.2 Files and I/O interfaces · pp. 36–37

- `bufio.NewScanner` **accepts any** `io.Reader`**.** The interface requires `Read(p []byte) (n int, err error)`. The `*os.File` returned by `os.Open` has that method, so it can be passed directly to the scanner.
  - The same conventions describe other capabilities. `io.Writer` writes, `io.Seeker` changes position, and `io.Closer` releases an open resource. Interfaces such as `io.ReadCloser` combine capabilities.

Listings 2.40 and 2.41 show the matching method signatures. The file can supply bytes to the scanner because `*os.File` implements `io.Reader`.

```go
// io.Reader
type Reader interface {
	Read(p []byte) (n int, err error)
}

// os.File
func (f *File) Read(b []byte) (n int, err error)
```

### 2.8.3 Integrating the scanner loop · pp. 37–38

- Open the file, pass it to `bufio.NewScanner`, and loop with `for scanner.Scan()`.
  - Split each line with `strings.Fields(scanner.Text())` and add its word count to a running total.
  - Check `scanner.Err()` after the loop before printing the count. A token that exceeds the scanner’s buffer limit can cause a scan error.

Listing 2.42 switches to streaming while keeping the existing word splitting. This excerpt assumes the argument check in 2.7.2 has already run.

```go
file, err := os.Open(os.Args[1])
if err != nil {
	log.Println(err)
	os.Exit(1)
}

scanner := bufio.NewScanner(file)
var wordCount int
for scanner.Scan() {
	words := strings.Fields(scanner.Text())
	wordCount += len(words)
}
if scanner.Err() != nil {
	log.Println(scanner.Err())
	os.Exit(1)
}
fmt.Println("Found", wordCount, "words")
```

The multiple-file version in 2.9 closes each file before moving on.

### 2.8.4 Function types for modifying behavior · pp. 38–39

- **A function type lets you pass any function with the matching signature.** A scanner’s `bufio.SplitFunc` defines how to find the next token and how far to advance the input.
  - Use `scanner.Split(bufio.ScanWords)` to make each successful scan return one whitespace-separated word. The loop can then do just `wordCount++`.

Listings 2.43–2.45 show the function type and how to select a different splitter. `Split` receives the function itself. The scanner calls it to decide how many bytes to consume and which token to return.

```go
type SplitFunc func(data []byte, atEOF bool) (advance int, token []byte, err error)
```

```go
scanner := bufio.NewScanner(file)
scanner.Split(bufio.ScanWords)

var wordCount int
for scanner.Scan() {
	wordCount++
}
```

Keep the error check after the loop. A false return from `Scan` can mean either EOF or an error.

## 2.9 Reading multiple files · pp. 39–42

- **The counting operation stays the same. Apply it to each filename.**
  - `os.Args[1:]` selects all user-supplied arguments. `for _, filename := range os.Args[1:]` visits each filename. The blank identifier `_` discards the index.
  - With a slice, one range variable receives the index. Two receive the index and the value.
  - 2 different range loop forms for slices:
```go
stringList := []string{"A", "B", "C"}
// Single-value form gets just the index.
for index := range stringList {
	fmt.Println(index)
}
// Output:
// 0
// 1
// 2
// Two-value form gets the index and a copy of the value.
for index, value := range stringList {
	fmt.Println(index, value)
}
// Output:
// 0 A
// 1 B
// 2 C
// Discarding the index.
for _, value := range stringList {
	fmt.Println(value)
}
// Output:
// A
// B
// C
```

- Open and scan one file at a time. Log an open or scan error and continue with the next filename. Close each opened file and print its count after a successful scan.

Listing 2.46 brings the pieces together. The version below includes the package and imports and places the missing-filename message before `os.Exit(1)` so the message is printed.

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		log.Println("need to provide at least one filename!")
		os.Exit(1)
	}

	for _, filename := range os.Args[1:] {
		file, err := os.Open(filename)
		if err != nil {
			log.Printf("%s: %v", filename, err)
			continue
		}

		scanner := bufio.NewScanner(file)
		scanner.Split(bufio.ScanWords)
		var wordCount int
		for scanner.Scan() {
			wordCount++
		}
		if scanner.Err() != nil {
			log.Printf("scan error %s: %v", filename, scanner.Err())
			file.Close()
			continue
		}
		file.Close()
		fmt.Printf("%s: %d\n", filename, wordCount)
	}
}
```

Run it with `go run main.go words.txt words2.txt not_there.txt`. A missing file is reported independently of the counts for readable files.

## 2.10 Summary · p. 42

- Go’s standard library supplies the pieces for the final tool. `os` opens files, `bufio` scans words, and `fmt` and `log` report results.
- The chapter’s recurring workflow is to look up a function or type with `go doc`, try it with `go run`, and build an executable with `go build`.
