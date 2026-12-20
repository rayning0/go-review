# Chapter 3 — Primitive types and operators

*Go in Action, Second Edition*. Page references use the book’s printed numbering (pp. 43–67). The snippets are independent. Unless shown as declarations or complete functions, put them inside a function and import the packages they use.

## String Formatting

`fmt.Printf` writes formatted text to standard output. Its format string contains **verbs** such as `%s` and `%d` that tell Go how to display each argument. Include `\n` when you want a trailing newline.

```go
fmt.Printf("%s scored %d\n", "Ada", 95) // Ada scored 95
```

**Common format verbs**

The examples below use `user := struct { Name string; ID int }{"Ada", 1}` and `x := 42`.

| Verb | Meaning | Example | Output |
| --- | --- | --- | --- |
| `%v` | Default format | `fmt.Printf("%v", []int{1, 2})` | `[1 2]` |
| `%+v` | Struct with field names | `fmt.Printf("%+v", user)` | `{Name:Ada ID:1}` |
| `%#v` | Go-syntax representation | `fmt.Printf("%#v", user)` | `struct { Name string; ID int }{Name:"Ada", ID:1}` |
| `%T` | Go type | `fmt.Printf("%T", 42)` | `int` |
| `%d` | Decimal integer | `fmt.Printf("%d", 42)` | `42` |
| `%b`, `%x` | Binary and hexadecimal integer | `fmt.Printf("%b / %x", 10, 10)` | `1010 / a` |
| `%c` | Character represented by a code point | `fmt.Printf("%c", '地')` | `地` |
| `%f` | Decimal float | `fmt.Printf("%.2f", 3.14159)` | `3.14` |
| `%e` | Scientific notation | `fmt.Printf("%.2e", 1200.0)` | `1.20e+03` |
| `%g` | Compact float: chooses decimal or scientific notation and strips insignificant trailing zeros | `fmt.Printf("%g", 1200.0)` | `1200` |
| `%s` | Plain string or byte slice | `fmt.Printf("%s", "go")` | `go` |
| `%q` | Quoted string with escapes | `fmt.Printf("%q", "a\tb")` | `"a\tb"` |
| `%t` | Boolean | `fmt.Printf("%t", true)` | `true` |
| `%p` | Pointer address in hexadecimal | `fmt.Printf("%p", &x)` | e.g. `0x14000104020` |
| `%%` | Literal percent sign, consumes no argument | `fmt.Printf("%d%%", 95)` | `95%` |

**Width, precision, and argument reuse**

- Width is a minimum. Values are right-aligned by default. Use `-` to left-align and `0` to pad numbers with zeros.
- For `%f`, precision sets the number of decimal places. For `%s`, it limits the number of Unicode code points printed.
- `%e` always uses scientific notation; `%f` always uses decimal notation. `%g` chooses the more compact form (using scientific notation for very large or very small values) and strips insignificant trailing zeros. For `%g`, precision is the maximum number of significant digits, not digits after the decimal point.
- An index like `[1]` selects the first argument again.

```go
fmt.Printf("|%5d|\n", 42)         // |   42|
fmt.Printf("|%-5d|\n", 42)        // |42   |
fmt.Printf("|%05d|\n", 42)        // |00042|
fmt.Printf("|%6.2f|\n", 1.2)      // |  1.20|
fmt.Printf("%.2f\n", 12.3456)     // 12.35
fmt.Printf("%.3g / %.3e / %.3f\n", 12345.6, 12345.6, 12345.6) // 1.23e+04 / 1.235e+04 / 12345.600
fmt.Printf("%.3s\n", "golang")    // gol
fmt.Printf("%[1]T: %[1]v\n", 3.14) // float64: 3.14
```

Use `fmt.Sprintf` with the same verbs when you need the formatted text as a string.

```go
message := fmt.Sprintf("%s scored %d%%", "Ada", 95)
// message == "Ada scored 95%"
```

[Go by Example: String Formatting](https://gobyexample.com/string-formatting) · [Go `fmt` documentation](https://pkg.go.dev/fmt)

## 3.1 Integer types · pp. 44–50

- **Integers store whole numbers within a range determined by their type.** Signed types can represent negative numbers. Unsigned types start at zero.
  - `int` and `uint` are 32 or 64 bits depending on the architecture. Sized types such as `int32` and `uint64` have the same width everywhere.
  - `byte` is an alias for `uint8`, commonly used for raw data. `rune` is an alias for `int32`, commonly used for Unicode code points.
- **An integer declared without an initializer starts at zero.** An untyped integer literal in a short declaration defaults to `int`. Prefixes let you write the same number in different bases, and underscores improve readability.

```go
var count int          // 0
var offset int64       // 0, with a fixed 64-bit width
n := 42                // int
fmt.Println(count, offset, n)
fmt.Println(0x2a, 0o52, 0b101010, 1_000) // 42 42 42 1000
```

### 3.1.1 Choosing an integer type · pp. 46–50

- **Start with `int` for everyday counts and indexes.** That’s what `len` and `cap` return. Use `int64` when you need its range or an API requires it, such as for a file offset. Choose smaller widths when a format, API, or measured memory requirement calls for them.
- **Unsigned arithmetic wraps around.** Use an explicit check to enforce a nonnegative input. A negative constant cannot be passed to a `uint` parameter, but converting a negative variable to `uint` succeeds and produces a large positive value.

```go
var remaining uint = 0
remaining--
fmt.Println(remaining == ^uint(0)) // true, the largest uint
```

```go
func acceptNonnegative(n int) error {
	if n < 0 {
		return fmt.Errorf("count must be nonnegative: %d", n)
	}
	return nil
}
```

- **A signed parameter can also support meaningful negative values.** For example, the last argument to `strings.Replace` limits the number of replacements, and a negative value requests all replacements.

```go
fmt.Println(strings.Replace("a a a", "a", "b", 1))  // b a a
fmt.Println(strings.Replace("a a a", "a", "b", -1)) // b b b
```

## 3.2 Floating-point number types · pp. 50–53

- **`float32` and `float64` approximate real numbers.** `float64` offers more precision and range and is the default for an untyped floating-point literal.
- Decimal literals can use an exponent. Hexadecimal floating-point literals use a binary exponent marked with `p`. Convert a typed integer explicitly when an operation needs a float.

```go
var small float32 = 1.5
large := 1.5e3
n := 12
fmt.Println(small, large, 0x1.8p+1, float64(n)) // 1.5 1500 3 12
```

### 3.2.1 Special floating-point values · p. 52

- **Floating-point operations can produce infinities or NaN.** Overflow can produce infinity, and an invalid operation such as taking the logarithm of a negative number can produce NaN.
  - `math.IsInf(x, 0)` checks either sign. Use `1` for positive infinity or `-1` for negative infinity.
  - Check NaN with `math.IsNaN`.

```go
f := 2.0
posInf := math.Pow(f, 10_000)
negInf := f - posInf
notANumber := math.Log(-f)

fmt.Println(math.IsInf(posInf, 0)) // true
fmt.Println(math.IsInf(negInf, 1)) // false
fmt.Println(math.IsNaN(notANumber)) // true
```

### 3.2.2 Choosing a floating-point type · pp. 52–53

- **Use `float64` by default.** Choose `float32` when an interface or data format requires it, or when a measured memory or performance benefit justifies the lower precision.

## 3.3 Complex number types · pp. 53–54

- **A complex number stores real and imaginary parts.** `complex64` uses two `float32` values, and `complex128` uses two `float64` values.
- Call `complex` to combine the parts, or use an expression with an imaginary literal. The built-ins `real` and `imag` extract the corresponding parts.

```go
a := complex(float32(1), float32(2)) // complex64
b := 1 + 2i                         // complex128
fmt.Println(a, real(b), imag(b))     // (1+2i) 1 2
```

## 3.4 Mathematical operators · pp. 54–56

- **The operand types control the calculation.** Integer division truncates toward zero. Use floating-point operands for a fractional quotient. Typed numeric operands generally need matching types.
- `%` gives the integer remainder. Bitwise operators work on integer bits, including AND (`&`), OR (`|`), XOR (`^`), bit clear (`&^`), and shifts (`<<` and `>>`).

```go
a, b := 7, 3
fmt.Println(a/b, a%b)         // 2 1
fmt.Println(float64(a) / float64(b)) // 2.3333333333333335

x, mask := 0b1100, 0b1010
fmt.Printf("%04b %04b %04b %04b\n", x&mask, x|mask, x^mask, x&^mask)
// 1000 1110 0110 0100
fmt.Println(x<<1, x>>1) // 24 6
```

## 3.5 The bool type · pp. 56–58

- **A `bool` is either `true` or `false` and defaults to `false`.** Comparisons produce boolean values. Join conditions with `&&` or `||`, and invert them with `!`. An `if` condition must be boolean.

```go
var ready bool
items := 4
if !ready && items > 0 {
	fmt.Println("items are waiting")
}
```

### 3.5.1 Boolean functions · pp. 56–58

- **A named boolean helper keeps the condition in one place.** Listing 3.17 puts the divisibility check in `IsEven`. The book’s working-hours example applies the same pattern to a condition involving both the day and the hour.

```go
func IsEven(i int) bool {
	return i%2 == 0
}

func main() {
	for _, n := range []int{1, 2, 3, 4} {
		if IsEven(n) {
			fmt.Printf("%d is even.\n", n)
		}
	}
}
```

## 3.6 Struct types · pp. 58–59

- **A struct bundles related values into named fields.** Use dot notation to read or update a field. A keyed struct literal sets fields by name, and omitted fields get their zero values.

```go
person := struct {
	name string
	age  int
}{name: "Andy"}

person.age = 42
fmt.Println(person.name, person.age) // Andy 42
```

### 3.6.1 Structs as types · p. 59

- **Name the struct type when you want to reuse it.** One declaration can serve variables, parameters, return values, and other types that use the same shape.

```go
type Person struct {
	name string
	age  int
}

func describe(p Person) string {
	return fmt.Sprintf("%s is %d", p.name, p.age)
}
```

## 3.7 Pointer types · pp. 59–62

- **A pointer holds the address of a value.** If `n` is an `int`, `&n` gets its address and has type `*int`. A pointer’s zero value is `nil`.

```go
n := 10
var p *int
p = &n
fmt.Println(p == &n) // true
```

### 3.7.1 Dereferencing pointers · pp. 60–61

- **`*p` accesses the value at the address in `p`.** Reading through it gives the value. Assigning through it updates the original. Dereferencing `nil` panics.

```go
n := 10
p := &n
value := *p // copy the current int
*p = 20
fmt.Println(value, n) // 10 20
```

### 3.7.2 Creating pointers with new and literals · p. 62

- **`new(T)` returns a pointer to a zero value of type `T`.** Taking the address of a struct literal lets you initialize fields at the same time.

```go
n := new(int)
p := &struct{ name string }{name: "Andy"}
fmt.Println(*n, p.name) // 0 Andy
```

## 3.8 The string type · pp. 62–67

- **A string is an immutable sequence of bytes.** Go source text and ordinary Unicode string literals use UTF-8. String values can also contain arbitrary bytes, so choose a byte operation or a Unicode operation based on the data.

### 3.8.1 Interpreted strings · p. 63

- Double quotes allow escapes such as `\n` for a newline, `\t` for a tab, and `\u5730` for a Unicode code point. You can also write the Unicode text directly.

```go
fmt.Println("first line\nsecond line")
fmt.Println("\u5730", "地") // 地 地
```

### 3.8.2 Raw string values · p. 63

- Backticks preserve literal backslashes and newlines. This is useful for multiline text and regular expressions.

```go
pattern := `\d+\s+words`
fmt.Println(pattern) // \d+\s+words
```

### 3.8.3 String operations · p. 64

- Use `+` to concatenate and `==` to compare. A string index gives a byte, and a slice expression selects a byte range.

```go
s := "hello" + " world"
fmt.Println(s == "hello world") // true
fmt.Println(s[0], s[:5])        // 104 hello
```

### 3.8.4 len() and Unicode characters · pp. 64–66

- **`len(s)` returns bytes.** The chapter’s `"地鼠"` example contains two code points, each encoded with three UTF-8 bytes.
  - Incrementing an index one at a time visits the individual bytes. Casting each byte to a string does not decode the original UTF-8.

```go
s := "地鼠"
fmt.Println(len(s))        // 6
fmt.Printf("% x\n", []byte(s)) // e5 9c b0 e9 bc a0
```

### 3.8.5 Iterating Unicode strings using a range loop · p. 66

- **A range loop decodes one UTF-8 rune per iteration.** Its index is the byte offset where the rune begins.

```go
for i, r := range "地鼠" {
	fmt.Printf("%d:%c ", i, r)
}
// 0:地 3:鼠
```

### 3.8.6 The rune type · pp. 66–67

- **A rune represents a Unicode code point.** Use `unicode` for properties and case conversion and `unicode/utf8` for information about the encoded bytes.

```go
r := 'À'
fmt.Println(unicode.IsLetter(r), unicode.IsUpper(r), utf8.RuneLen(r))
fmt.Printf("%c\n", unicode.ToLower(r))
// true true 2
// à
```

### 3.8.7 Converting a string to a slice of runes · p. 67

- **Convert to `[]rune` when you need to index by code point.** The same string now has indexes `0` and `1`. Some visible characters contain more than one code point, so a rune count is not always a count of what the reader sees as characters.

```go
runes := []rune("地鼠")
fmt.Printf("%d %c\n", len(runes), runes[1]) // 2 鼠
runes[0] = '田'
fmt.Println(string(runes)) // 田鼠
```

## Summary · p. 67

- Use `int` and `float64` for ordinary numeric work. Choose a different type for a specific range, precision, or API requirement.
- Use booleans for conditions, structs to group data, and pointers when code needs to refer to an existing value.
- For strings, choose the unit first. Use byte indexing for bytes, `range` for sequential UTF-8 decoding, and `[]rune` for code-point indexing.
