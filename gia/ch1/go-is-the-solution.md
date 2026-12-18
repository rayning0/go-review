# Chapter 1 — Go is the solution

*Go in Action, Second Edition* by Joel Holmes, Andrew Walker with William Kennedy. Page references use the book’s printed numbering (pp. 1–12, PDF pp. 24–35).

## 1.1 The problems Go was built to solve · pp. 2–3

- Ken Thompson, Rob Pike, and Robert Griesemer began designing Go at Google in 2007. Large codebases made builds slow, and safe concurrent programming in C++ was difficult. Go became open source in 2009 and reached 1.0 in 2012.
- **Five design goals.** Fast compilation, efficient execution, built-in concurrency, ease of programming, and standard tools for formatting, testing, and dependency management.

## 1.2 Fast compilation and type safety · p. 3

- **Import dependencies are acyclic.** A package is a unit of Go code that other packages can use through an import. If A imports B, B cannot depend on A, even indirectly. This gives the build a well-defined dependency order.
- **Every ordinary import must be used.** The compiler rejects imports that the source never references.
- **Type inference keeps declarations short.** The compiler determines a variable’s type from context. With `n := 42`, it infers `int` and checks subsequent uses of `n` against that type.

### 1.2.1 Development speed · pp. 3–4

- **Packages must explicitly declare their imports.** When compiling a package, the compiler examines only those directly imported packages. The build still handles indirect dependencies in dependency order.
- **Fast compilation shortens the edit–run loop.** Developers can build and check changes frequently while keeping the guarantees of static type checking.

### 1.2.2 Type safety · p. 4

- **Static type checking means the compiler checks how values are used BEFORE the program runs.** In listing 1.2, `number` is an `int` and `str` is a `string`. The compiler rejects `number = str`. Type mismatched code won't fail when it runs. It will never run at all. The compiler rejects it outright.
- **Dynamic type errors can surface only when a faulty path runs.** In listing 1.1, Python raises an `AttributeError` when code calls `.strip()` on `None`. Go won't let this error compile.
- Code example: [type_safety.go](type_safety.go)

**Listing 1.2 — a rejected assignment.** This example intentionally fails to compile.

```go
var number int
var str string

number = 1
str = "one"
number = str // cannot use str (variable of type string) as int in assignment
```

## 1.3 Efficient execution · p. 5

- Efficient execution covers how the runtime manages memory, how the binary gets from your machine to the target, and how Go programs work alongside existing native code.
- **Native code** is machine code for a target processor. Go compiles to native code and includes a **runtime**, the support code that manages services such as scheduling and memory.
- **Go is garbage collected: you do not manually allocate or free memory.** It automatically reclaims memory the program can no longer reach. Go’s collector does most of its work concurrently with the application to keep pauses very short. You get performance characteristics of a compiled, native language without
memory management responsibility that historically comes with it.
- `cgo` lets Go call C or `C++` code directly. Teams can use existing C libraries while migrating incrementally. A C-compatible wrapper can expose a `C++` library.
- **Go compiles to a single, statically linked binary by default, with no runtime dependencies and no shared libraries to install on the target machine.** You build your program, copy the binary, and run it. This simplicity matters. It's a reason Go became the main language for container tooling: Docker and Kubernetes both ship as self-contained binaries. Both are written in Go.

## 1.4 Concurrency built in · pp. 5–6

- **Concurrency** means structuring work so multiple tasks can make progress over overlapping periods. **Parallelism** means tasks actually execute at the same time, for example on separate CPU cores. One core can run concurrent tasks by switching between them.
- [Share Memory by Communicating](https://go.dev/blog/codelab-share): "Instead of explicitly using locks to mediate access to shared data, Go encourages use of channels to pass references to data between goroutines. This approach ensures only 1 goroutine has access to the data at a given time."
- [Effective Go: Concurrency](https://go.dev/doc/effective_go#concurrency): "Concurrent programming in other languages is difficult due to subtleties required to implement correct access to shared variables. In Go, shared values are passed around on channels and never actively shared by separate execution threads. Only 1 goroutine has access to the value at any given time. Data races cannot occur, by design. To encourage this way of thinking, we reduced it to a slogan:
  > Do not communicate by sharing memory; instead, share memory by communicating."
- **Communicating sequential processes (CSP)** is Tony Hoare’s model of independent processes coordinating by exchanging messages: **Do not communicate by sharing memory; instead, share memory by communicating.**
- **Shared memory** is data multiple tasks can access. Unsynchronized access can produce a **data race** when at least one task writes the same location. A **deadlock** occurs when tasks are stuck waiting for conditions that none of them can make happen.

### 1.4.1 Goroutines · pp. 6–7

- **A goroutine is a lightweight unit of execution managed by Go’s runtime.** A call such as `go myFunction()` runs the function in a new goroutine, while the caller can keep going.
- **The scheduler assigns runnable goroutines to operating-system threads.** An OS thread is a unit of execution managed by the operating system. Figure 1.2 shows the scheduler running another goroutine while the first waits for I/O, then resuming the first when it’s ready.
- Code examples: [goroutine_basic.go](goroutine_basic.go), [goroutine_slow.go](goroutine_slow.go)

![Goroutines](../img/fig1-2.png)

- **Goroutines start with small stacks.** A stack holds active function calls and their local state. Figure 1.4 shows a roughly 2 KB initial stack for its handler goroutine. The runtime can grow the stack as needed.
- OS thread memory: **8 MB** on Linux, **1 MB** on Windows, and **512 KB** on macOS. This allows tens of thousands of OS threads to run on laptop.
- Goroutine memory: **2 KB**. This allows millions of goroutines to run on laptop. "A single Go program can comfortably run thousands of goroutines at once."

**Start a goroutine with `go`.** In this version of the slow-work example, the main goroutine continues while the worker runs. The final receive waits for the worker before `main` returns.

```go
func main() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		DoSomethingSlow()
	}()

	fmt.Println("Resuming the main task...")
	<-done
}

func DoSomethingSlow() {
	time.Sleep(time.Second)
	fmt.Println("Slow work finished")
}
```

### 1.4.2 Channels and context · p. 7

- For goroutines to be useful, they need a way to communicate safely. **Channels: typed, synchronized conduits that let goroutines send data to each other without sharing memory**. Shown in Fig 1.3:
- Code example: [channels.go](channels.go)

![Channels](../img/fig1-3.png)

- **A channel is a synchronized mailbox. One goroutine places a value into it; another takes that value out. The exchange is atomic: both goroutines know it happened, and neither needs a mutex or a condition variable to make it safe.** The channel itself handles the synchronization, so coordinating goroutines becomes a matter of passing values rather than guarding shared memory by hand. "Don’t communicate by sharing memory; share memory by communicating."
- **Goroutines are cheap to start, but we also need a way to stop them (with** `context.Context` **package).** When a user disconnects, a deadline passes, or a request is canceled, goroutines still running on behalf of that work need a clean exit. Go’s `context` package gives exactly that: a cancellation signal and optional deadline that flows through an entire call chain, letting every goroutine in a pipeline shut down gracefully when the work is no longer needed.
- [Understanding Go's CSP Model: Goroutines and Channels](https://dev.to/leapcell/understanding-gos-csp-model-goroutines-and-channels-4i87)
- [Go Concurrency Visually Explained — Channel](https://blog.stackademic.com/go-concurrency-visually-explained-channel-c6f88070aafa)

**Send and receive through a channel.** `channel <- value` sends and `<-channel` receives. Here, each receive on an unbuffered channel waits for its matching send.

```go
func main() {
	channel := make(chan string)
	output := make(chan string)

	go func() {
		s := <-channel
		output <- s + "World!"
	}()
	go func() {
		channel <- "Hello, "
	}()

	fmt.Println(<-output) // Hello, World!
}
```

**Observe cancellation with `ctx.Done()`.** This example deadline lets a worker stop waiting for input even if nothing arrives on `jobs`.

```go
func worker(ctx context.Context, jobs <-chan string) {
	select {
	case job, ok := <-jobs:
		if ok {
			fmt.Println(job)
		}
	case <-ctx.Done():
		fmt.Println(ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	worker(ctx, make(chan string)) // context deadline exceeded
}
```

### 1.4.3 A request’s life cycle · pp. 7–8

- Picture a Go web service handling 1 HTTP request (figure 1.4). A request arrives, and **the server starts a goroutine to handle it: a few kilobytes of stack with nothing to configure. That goroutine may start others**, one to query a database and another to call a downstream API, and they coordinate by passing results over channels.
- **A context travels with the request the whole way down**: if the client disconnects or a deadline passes, every goroutine in the chain sees the cancellation and winds down.
- When the response goes out, the **garbage collector reclaims whatever the request allocated**, with no manual cleanup and no perceptible pause. **The whole service is a single static binary**, copied onto the machine and run with nothing to install.

![Life cycle of single HTTP request](../img/fig1-4.png)

- Building the same service the conventional way would carry a cost at every step, and Go’s design choices answer each one directly:
  - Handling each request on its own operating-­system thread would cost about 1 MB of stack apiece and cap a server in the low thousands of concurrent requests
  - Go’s goroutines start at a few kilobytes, so the same machine can carry tens of thousands.
  - Coordinating those threads through shared memory would mean locks, along with the intermittent races that come from getting them wrong; a channel moves the data instead and leaves nothing to lock.
  - Letting the work run with no cancellation signal would leave the child goroutines running long after the client has disconnected, piling up results no one will read; context is the off switch.
  - Shipping a language runtime and its shared libraries alongside your program would create a version-matching problem on every machine you deploy to, whereas a single static binary is just a file you copy.
- What is rare is that Go makes all of it cheap at the same time.
- **Fan out** means handing parts of the work to multiple workers. In figure 1.4, an HTTP handler starts 2 goroutines. One queries the database, and the other calls a downstream API. Both receive the request context.
- **Fan in** means collecting the workers’ results. The handler receives the results through channels, combines them, and writes the response.
- If the client disconnects or the deadline expires, workers that observe the cancellation signal can stop early. Once the request’s allocations are unreachable, the garbage collector can reclaim them.

**Fan out and collect results within the request lifetime.** This handler excerpt passes the request context to two operations and collects their results. The two-slot channel lets each worker publish its single result even if the handler returns early. The example assumes `queryDB` and `callAPI` honor cancellation.

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	type result struct {
		text string
		err  error
	}
	results := make(chan result, 2)

	run := func(fetch func(context.Context) (string, error)) {
		text, err := fetch(ctx)
		results <- result{text: text, err: err}
	}
	go run(queryDB)
	go run(callAPI)

	var parts []string
	for range 2 {
		select {
		case <-ctx.Done():
			return
		case res := <-results:
			if res.err != nil {
				http.Error(w, "upstream failed", http.StatusBadGateway)
				return
			}
			parts = append(parts, res.text)
		}
	}
	fmt.Fprintln(w, strings.Join(parts, " "))
}
```

## 1.5 Simplicity by design · pp. 9–10

- **Go is defined not only by what it includes but by what it deliberately leaves out.**
  - There are no classes, no class-based inheritance hierarchies, no operator overloading, and no manual memory management.
  - Go does support `struct embedding`, which lets one type promote the fields and methods of another, but this is composition rather than inheritance: there is no type hierarchy, no virtual dispatch, and no implicit “is-a” relationship between the two types.
- **One of the most striking things about Go’s specification is how short it is.**
  - The language has few keywords and leaves out implicit conversions and exceptions.
- **Instead of using classes and class hierarchies, you build types by composing simpler ones. Go's type system favors composition over inheritance.**
  - Behavior accumulates in base classes that no single engineer fully understands, and changing anything near the root of the tree risks breaking code farther up the chain.
  - Go code tends to stay readable as it grows. You define a `struct` to hold data, attach methods to define its behavior, and embed structs together to model more complex concepts. Figure 1.5 shows a truck composed from passenger and cargo capabilities.
- **An** `interface` **in Go is a set of method signatures, and any type that implements those methods satisfies the interface without explicitly declaring that it does.**
  - You can define an interface after the types it describes already exist, with no changes to those types required.
  - `Implicit satisfaction` encourages small, focused interfaces and makes implementations easier to substitute in tests.
- **Go 1.18 added** `generics`**, type parameters that let you write functions and data structures that work across a range of types with full compile-time type safety.**
  - Generics are useful when code needs to work across types and interfaces are a poor fit.
- Code examples: [struct_basic.go](struct_basic.go), [struct_methods.go](struct_methods.go), [interfaces.go](interfaces.go), [generics.go](generics.go)

**Structs, methods, and interfaces.** `Person` holds data, and its receiver method gives it behavior. Both `Person` and `Cat` satisfy `Describer` by defining `Describe() string`.

```go
type Person struct {
	FirstName string
	LastName  string
}

func (p Person) Describe() string {
	return p.FirstName + " " + p.LastName
}

type Cat struct {
	Name string
}

func (c Cat) Describe() string {
	return c.Name + " the cat"
}

type Describer interface {
	Describe() string
}

func PrintDescription(d Describer) {
	fmt.Println(d.Describe())
}

func main() {
	PrintDescription(Person{FirstName: "Andy", LastName: "Walker"})
	PrintDescription(Cat{Name: "Barry"})
}
```

**Composition through embedding.** This small example follows the truck in figure 1.5. A `Truck` combines two types, and their fields can be accessed directly.

```go
type PassengerSpace struct{ Seats int }
type CargoSpace struct{ CapacityKg int }

type Truck struct {
	PassengerSpace
	CargoSpace
}

func main() {
	truck := Truck{PassengerSpace{Seats: 2}, CargoSpace{CapacityKg: 1000}}
	fmt.Println(truck.Seats, truck.CapacityKg) // 2 1000
}
```

**Generics.** `int | float64` constrains the type parameter. Each call uses one type for all inputs and the result.

```go
func SumNumbers[N int | float64](numbers ...N) N {
	var total N
	for _, number := range numbers {
		total += number
	}
	return total
}

func main() {
	fmt.Println(SumNumbers(1, 2, 3))       // 6
	fmt.Println(SumNumbers(1.5, 2.5, 3.5)) // 7.5
}
```

## 1.6 World-class tooling · pp. 10–11

- **Go ships with a built-in formatting tool,** `gofmt`**, which parses your source code and rewrites it into a single layout with consistent indentation, spacing, and alignment.**
  - Rob Pike sums up the tradeoff. “Gofmt’s style is no one’s favorite, yet gofmt is everyone’s favorite.”
- **At Google, software engineering happens at a scale where inconsistency compounds.**
  - Code formatted differently by different engineers slows down code review.
  - Builds that are not reproducible create intermittent failures that are expensive to debug.
  - Tests that require framework setup are tests that some engineers will skip.
- **Every installation of Go includes the following tools:**
  - `go build` compiles your program.
  - `go run` compiles and runs a program in a single step.
  - `go fmt` formats your code according to the official Go style.
  - `go test` runs your tests, with support for subtests, benchmarks, and fuzzing.
  - `go vet` flags common mistakes the compiler allows.
  - `go doc` displays documentation drawn from source code.
  - `go mod` manages dependencies. `go.mod` records version requirements and `go.sum` records checksums used to verify downloads.
- **A shared workflow helps engineers move between Go projects.**
  - Teams use the same commands to format, build, and test their code.
  - `go test -bench` runs benchmarks with the standard installation. The book points to Appendix A’s vector search service as an example of performance-sensitive code.

## 1.7 What this book covers · pp. 11–12

- **The following chapters build on the foundation laid here, moving from language fundamentals (types, collections, and Go’s composition model) to the problems that arise in real codebases:**
  - Consistent error handling, testable concurrent code, and organizing a multimodule project.
  - Two appendices put Go to work in a vector search service and an LLM integration.
- **The language has grown, adding generics in 2022 and continuously improving its tooling, but its essential character has not changed.**
  - Go still emphasizes a small language, CSP-inspired concurrency, fast compilation, and a toolchain that ships as one download.
- **Every constraint in Go, every feature deliberately left out, and every tool included from day one was a response to a real problem they had personally encountered while building real systems for real organizations.**
  - Docker, Kubernetes, Terraform, Vault, CockroachDB, and InfluxDB illustrate the large, concurrent, performance-sensitive systems Go was designed to support.
