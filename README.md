# Go Learning Journey

A comprehensive collection of Go (Golang) examples covering fundamental concepts to advanced topics like concurrency, REST APIs, and MongoDB integration.

## Table of Contents

- [Getting Started](#getting-started)
- [Basic Concepts](#basic-concepts)
- [Data Structures](#data-structures)
- [Control Flow](#control-flow)
- [Functions and Methods](#functions-and-methods)
- [File Operations](#file-operations)
- [Web Development](#web-development)
- [Concurrency](#concurrency)
- [Project Structure](#project-structure)

## Getting Started

### Prerequisites

- Go 1.16 or higher
- MongoDB (for database examples)
- Basic understanding of programming concepts

### Running Examples

Each directory contains a standalone Go program. To run any example:

```bash
cd <directory-name>
go run main.go
```

## Basic Concepts

### 01. Hello World
**Directory:** [01hello](01hello)

Simple "Hello World" program demonstrating basic Go syntax and package structure.

```bash
go run 01hello/main.go
```

### 02. Variables
**Directory:** [02variables](02variables)

Learn about variable declarations, types, and type inference in Go.

**Key Topics:**
- Variable declaration with `var`
- Type inference
- Short declaration operator `:=`
- Constants
- Zero values

### 03. User Input
**Directory:** [03userinput](03userinput)

Reading user input from the console using `bufio.Reader`.

**Key Topics:**
- `bufio` package
- Reading from `os.Stdin`
- String manipulation

### 05. Type Conversion
**Directory:** [05conversion](05conversion)

Converting between different data types in Go.

**Key Topics:**
- `strconv` package
- Converting strings to numbers
- Error handling with conversions

### 06. Time
**Directory:** [06mytime](06mytime)

Working with dates and time in Go.

**Key Topics:**
- `time` package
- Current time and date formatting
- Creating custom dates
- System information (`runtime.NumCPU()`)

## Data Structures

### 07. Pointers
**Directory:** [07pointers](07pointers)

Understanding pointers and memory addresses in Go.

**Key Topics:**
- Pointer declaration
- Address operator `&`
- Dereference operator `*`
- Modifying values through pointers

### 08. Arrays
**Directory:** [08myarray](08myarray)

Working with fixed-size arrays.

**Key Topics:**
- Array declaration
- Array initialization
- Array length with `len()`

### 09. Slices
**Directory:** [09Slices](09Slices)

Dynamic arrays in Go - slices.

**Key Topics:**
- Creating slices with `make()`
- `append()` function
- Slice operations
- Sorting with `sort` package
- Removing elements from slices

### 10. Maps
**Directory:** [10mymaps](10mymaps)

Key-value pairs using maps.

**Key Topics:**
- Creating maps with `make()`
- Adding and retrieving values
- Deleting map entries
- Map length

### 11. Structs
**Directory:** [11mystructs](11mystructs)

Custom data types using structs.

**Key Topics:**
- Struct definition
- Struct initialization
- Accessing struct fields
- Formatted printing with `%+v`

## Control Flow

### 12. If-Else
**Directory:** [12ifelse](12ifelse)

Conditional statements in Go.

**Key Topics:**
- `if-else` statements
- `else if` chains
- Short statement before condition

### 13. Switch Case
**Directory:** [13switchcase](13switchcase)

Switch statements for cleaner conditionals.

**Key Topics:**
- `switch` statements
- `case` evaluation
- `fallthrough` keyword
- `default` case

### 14. Loops
**Directory:** [14loops](14loops)

Iteration in Go using `for` loops.

**Key Topics:**
- Traditional `for` loop
- Range-based loops
- `continue` and `break`
- `goto` statement

## Functions and Methods

### 15. Functions
**Directory:** [15function](15function)

Defining and using functions.

**Key Topics:**
- Function declaration
- Parameters and return values
- Multiple return values
- Variadic functions

### 16. Methods
**Directory:** [16methods](16methods)

Methods attached to structs.

**Key Topics:**
- Method receivers
- Value receivers vs pointer receivers
- Method syntax

### 17. Defer
**Directory:** [17defer](17defer)

The `defer` statement for delayed execution.

**Key Topics:**
- `defer` keyword
- LIFO (Last In, First Out) execution
- Use cases for cleanup operations

## File Operations

### 18. Files
**Directory:** [18files](18files)

Reading and writing files.

**Key Topics:**
- Creating files with `os.Create()`
- Writing to files with `io.WriteString()`
- Reading files with `ioutil.ReadFile()`
- File closing with `defer`

## Web Development

### 19. Web Requests
**Directory:** [19webrequest](19webrequest)

Making HTTP GET requests.

**Key Topics:**
- `net/http` package
- `http.Get()` method
- Reading response body
- Response handling

### 20. URL Parsing
**Directory:** [20url](20url)

Parsing and constructing URLs.

**Key Topics:**
- `net/url` package
- URL components (scheme, host, path, query)
- Query parameter parsing
- Building URLs programmatically

### 21. JSON Handling
**Directory:** [21bitmorejson](21bitmorejson)

Working with JSON data.

**Key Topics:**
- `encoding/json` package
- JSON marshaling (encoding)
- JSON unmarshaling (decoding)
- Struct tags
- Validating JSON

### 21. Web Request Verbs
**Directory:** [21webreqverbs](21webreqverbs)

HTTP methods - GET, POST, PUT, DELETE.

**Key Topics:**
- GET requests
- POST requests with JSON
- Form data submission with `PostForm()`
- Response handling

### 22. Models & Routing
**Directory:** [22models](22models)

Introduction to Gorilla Mux router.

**Key Topics:**
- `github.com/gorilla/mux` package
- Route handling
- HTTP server setup

### 24. REST API
**Directory:** [24buildapi](24buildapi)

Building a complete REST API with CRUD operations.

**Key Topics:**
- RESTful API design
- CRUD operations (Create, Read, Update, Delete)
- In-memory data storage
- JSON responses
- Route parameters

**API Endpoints:**
- `GET /` - Home route
- `GET /courses` - Get all courses
- `GET /courses/{id}` - Get one course
- `POST /course` - Create a course
- `PUT /course/{id}` - Update a course
- `DELETE /course/{id}` - Delete a course

### 25. MongoDB API
**Directory:** [25mangoapi](25mangoapi)

Full-stack API with MongoDB integration.

**Project Structure:**
```
25mangoapi/
├── main.go           # Entry point
├── controller/       # Business logic and DB operations
│   └── controller.go
├── model/           # Data models
│   └── model.go
└── router/          # Route definitions
    └── router.go
```

**Key Topics:**
- MongoDB integration with `go.mongodb.org/mongo-driver`
- MVC architecture
- Database CRUD operations
- Connection management

**API Endpoints:**
- `GET /api/movies` - Get all movies
- `POST /api/movies` - Add a movie
- `PUT /api/movies/{id}` - Mark movie as watched
- `DELETE /api/movies/{id}` - Delete a movie
- `DELETE /api/deleteallmovie` - Delete all movies

### Server
**Directory:** [Server](Server)

Basic HTTP server with multiple endpoints.

**Key Topics:**
- HTTP server setup
- Multiple route handlers
- JSON responses
- Form data handling

**Endpoints:**
- `GET /` - Hello World
- `GET /get` - JSON response
- `POST /post` - Echo POST body
- `POST /postfrom` - Form data handler

## Concurrency

### 26. Goroutines
**Directory:** [26goroutines](26goroutines)

Concurrent programming with goroutines.

**Key Topics:**
- `go` keyword
- Goroutines basics
- `sync.WaitGroup`
- `sync.Mutex` for race condition prevention
- Concurrent HTTP requests

### 27. Mutex and WaitGroups
**Directory:** [27mutexAndAwaitGroups](27mutexAndAwaitGroups)

Thread-safe operations with mutexes.

**Key Topics:**
- `sync.Mutex` for write locks
- `sync.RWMutex` for read/write locks
- `sync.WaitGroup` for goroutine synchronization
- Concurrent slice operations

### 28. Channels
**Directory:** [28channels](28channels)

Communication between goroutines using channels.

**Key Topics:**
- Channel creation with `make()`
- Sending and receiving data
- Buffered vs unbuffered channels
- Channel direction (`chan<-`, `<-chan`)
- Closing channels

## Project Structure

```
mygolang-lco/
├── 01hello/              # Hello World
├── 02variables/          # Variables & constants
├── 03userinput/          # Console input
├── 05conversion/         # Type conversion
├── 06mytime/             # Time & date
├── 07pointers/           # Pointers
├── 08myarray/            # Arrays
├── 09Slices/             # Slices
├── 10mymaps/             # Maps
├── 11mystructs/          # Structs
├── 12ifelse/             # Conditionals
├── 13switchcase/         # Switch statements
├── 14loops/              # Loops
├── 15function/           # Functions
├── 16methods/            # Methods
├── 17defer/              # Defer keyword
├── 18files/              # File I/O
├── 19webrequest/         # HTTP requests
├── 20url/                # URL parsing
├── 21bitmorejson/        # JSON handling
├── 21webreqverbs/        # HTTP methods
├── 22models/             # Gorilla Mux basics
├── 24buildapi/           # REST API
├── 25mangoapi/           # MongoDB API (MVC)
│   ├── controller/
│   ├── model/
│   └── router/
├── 26goroutines/         # Goroutines
├── 27mutexAndAwaitGroups/ # Mutex & WaitGroups
├── 28channels/           # Channels
├── QA50/                 # Practice questions
└── Server/               # HTTP server
```

## Running the Projects

### Basic Examples
```bash
cd <directory>
go run main.go
```

### API Projects (22models, 24buildapi, Server)
```bash
cd <directory>
go run main.go
# Server will start on http://localhost:4000
```

### MongoDB API (25mangoapi)
1. Ensure MongoDB is running
2. Update connection string in `controller/controller.go`
3. Run the application:
```bash
cd 25mangoapi
go run main.go
# API will be available at http://localhost:4000/api/movies
```

## Dependencies

Major external packages used:
- **Gorilla Mux**: `github.com/gorilla/mux` - HTTP router
- **MongoDB Driver**: `go.mongodb.org/mongo-driver` - MongoDB connectivity

Install dependencies:
```bash
go mod download
```

## Learning Path

**Recommended Order:**

1. **Basics** (01-06): Start with Hello World, variables, and basic I/O
2. **Data Structures** (07-11): Learn arrays, slices, maps, and structs
3. **Control Flow** (12-14): Master conditionals and loops
4. **Functions** (15-17): Understand functions, methods, and defer
5. **I/O Operations** (18-21): File handling, HTTP, URLs, and JSON
6. **Web Development** (22-25, Server): Build APIs and integrate databases
7. **Concurrency** (26-28): Master goroutines, mutexes, and channels

## Tips for Learning

- Run each example and modify the code to see how it behaves
- Try breaking the code intentionally to understand error messages
- Read the official Go documentation alongside these examples
- Practice writing your own variations of each example
- Start building small projects combining multiple concepts

## Resources

- [Official Go Documentation](https://golang.org/doc/)
- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Tour](https://tour.golang.org/)

## License

This project is open source and available for learning purposes.

## Author

**Satvik Patil**

---

Happy Learning! 🚀
