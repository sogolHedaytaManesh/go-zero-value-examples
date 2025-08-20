# Go Zero Value Examples

This repository provides practical examples for distinguishing **real zeros** from **unset values** in Go.  
Based on the concepts from the article: [Zero Isn’t Always Hero: When Go’s Defaults Betray You](https://medium.com/@sogol.hedayatmanesh/zero-isnt-always-hero-when-go-s-defaults-betray-you-3fb30da649a7)

---

## 🗂 Repository Structure
```
go-zero-value-examples/
├── README.md
├── pointers_example.go
├── sql_null_example.go
├── wrapper_type_example.go
└── json_example.go

```
---

## How to Run the Examples

### Clone the repo
```bash
  git clone git@github.com:sogolHedaytaManesh/go-zero-value-examples.git
```

### `pointers_example.go`
Demonstrates using **pointers** to distinguish between unset values and zero values in structs.

**Run:**
```bash
 go run pointers_example.go
```

###  `sql_null_example.go`
Shows how to use sql.Null* types to separate the value from its validity when interacting with databases.

**Run:**
```bash
  go run sql_null_example.go
```
###  `wrapper_type_example.go`
Introduces custom wrapper types to explicitly track whether a value is set, independent of its zero value.

**Run:**
```bash
  go run wrapper_type_example.go
```

### `json_example.go`
Illustrates how JSON serialization works with pointers and omitempty to distinguish between unset and zero values.

**Run:**
```bash
  go run json_example.go
```

## Key Takeaways
- Zero values in Go are useful, but they don’t always mean a “real” zero.
- Use pointers or wrapper types when you need to distinguish unset from zero.
- For APIs and JSON, omitempty with pointers preserves the difference.
- For databases, consider sql.Null* types or ORM equivalents.

