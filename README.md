# fmjson

A fork of Go 1.24.13's standard library `encoding/json` with field mask support. Retains full standard library JSON encoding/decoding capabilities while adding struct tag-based field filtering during serialization.

## Installation

```bash
go get github.com/bzssm/field_mask_json
```

Requires **Go 1.24+**.

## Quick Start

```go
package main

import (
	"fmt"

	fmjson "github.com/bzssm/field_mask_json"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name,masks:public"`
	Email string `json:"email,masks:private"`
	Age   int    `json:"age,masks:public"`
}

func main() {
	u := User{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 30}

	// With "public" mask: only fields tagged masks:public (and untagged fields) are included
	b, _ := fmjson.Marshal(u, "public")
	fmt.Println(string(b))
	// Output: {"id":1,"name":"Alice","age":30}

	// Without masks: all fields are included (identical to standard library behavior)
	b, _ = fmjson.Marshal(u)
	fmt.Println(string(b))
	// Output: {"id":1,"name":"Alice","email":"alice@example.com","age":30}
}
```

## Tag Syntax

Extends the standard `json` struct tag with a `masks:` option:

```
json:"field_name,masks:mask1|mask2"
```

- Multiple masks are separated by `|`, meaning the field belongs to any of the listed masks
- Can be combined with `omitempty`: `json:"name,omitempty,masks:public"`
- Fields without `masks:` are not affected by mask filtering and are always included
- Mask names may contain letters, digits, `-`, and `_`

## Usage

### Multiple Masks (OR Semantics)

When multiple mask arguments are passed, a field is included if its mask list intersects with the provided masks:

```go
type User struct {
	Name  string `json:"name,masks:public"`
	Email string `json:"email,masks:private"`
	Age   int    `json:"age,masks:public|private"`
}

u := User{Name: "Alice", Email: "alice@example.com", Age: 30}
b, _ := fmjson.Marshal(u, "public", "private")
// Output: {"name":"Alice","email":"alice@example.com","age":30}
```

### Nested Structs

Mask filtering is applied recursively to nested and embedded structs:

```go
type Address struct {
	City    string `json:"city,masks:public"`
	ZipCode string `json:"zip_code,masks:private"`
}
type User struct {
	Name    string  `json:"name,masks:public"`
	Address Address `json:"address"`
}

u := User{Name: "Alice", Address: Address{City: "NYC", ZipCode: "10001"}}
b, _ := fmjson.Marshal(u, "public")
// Output: {"name":"Alice","address":{"city":"NYC"}}
```

### With omitempty

`omitempty` works as expected — zero-value fields are omitted after mask filtering:

```go
type User struct {
	Name  string `json:"name,omitempty,masks:public"`
	Email string `json:"email,masks:public"`
}

u := User{Name: "", Email: "alice@example.com"}
b, _ := fmjson.Marshal(u, "public")
// Output: {"email":"alice@example.com"}
```

### MarshalIndent

`MarshalIndent` also accepts mask arguments:

```go
b, _ := fmjson.MarshalIndent(u, "", "  ", "public")
```

## Error Handling

The following cases return an error:

- Duplicate mask names (e.g., `Marshal(u, "public", "public")`)
- Empty or blank string as a mask name
- Mask names containing invalid characters (only letters, digits, `-`, `_` are allowed)
- Malformed `masks:` tag (e.g., `masks:abc||def`)

## Compatibility

- When no mask arguments are passed, behavior is identical to the standard library `encoding/json`
- `Unmarshal`, `Decoder`, `Encoder`, and all other APIs remain consistent with the standard library
