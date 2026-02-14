# Field Mask JSON

## Marshal Mask

### Tag Format

1. Extend the `json` struct field tag with a `masks` option. Format: `json:"fieldName,masks:mask1|mask2|mask3"`
2. Mask names are separated by `|`
3. Can coexist with standard options like `omitempty`: `json:"fieldName,omitempty,masks:mask1|mask2"`
4. Mask name validation: only `[a-zA-Z0-9_-]` allowed, must not be empty or blank

### Function Signatures

```go
func Marshal(v any, masks ...string) ([]byte, error)
func MarshalIndent(v any, prefix, indent string, masks ...string) ([]byte, error)
```

- When no masks are provided, behavior is identical to the standard library (all fields are serialized)
- When masks are provided, only fields matching a mask AND fields without a mask tag are serialized

### Core Behavior

#### Basic Example

```go
type S struct {
    F1 string `json:"f1,masks:f1only|f2withf1"`
    F2 string `json:"f2,masks:f2only|f2withf1"`
    F3 string `json:"f3,masks:f3only"`
    F4 string `json:"f4"`
}

s := new(S)
fmjson.Marshal(s, "f1only")             // {"f1":"","f4":""}
fmjson.Marshal(s, "", " ")              // error: invalid mask
fmjson.Marshal(s, "f2withf1")           // {"f1":"","f2":"","f4":""}
fmjson.Marshal(s, "NoMatchedTag")       // {"f4":""}
fmjson.Marshal(s, "f1only", "f3only")   // {"f1":"","f3":"","f4":""}
fmjson.Marshal(s)                       // {"f1":"","f2":"","f3":"","f4":""} (no mask, full output)
```

#### Multiple Masks Semantics: Union (OR)

When multiple masks are passed, a field is included if its mask list contains **any one** of the provided masks.

#### Fields Without Mask Tag

Fields without a `masks:` tag (e.g., `F4` above) are not controlled by masks and are always included in output.

#### Interaction Between omitempty and masks

If a field has both `omitempty` and `masks`, after the field is selected by mask, the omitempty rule still applies — if the field value is empty, it is omitted.

```go
type S struct {
    F1 string `json:"f1,omitempty,masks:m1"`
}

s := &S{F1: ""}
fmjson.Marshal(s, "m1")  // {} (mask matches but omitempty takes effect, empty value omitted)
```

#### Nested Structs: Recursive Application

Nested struct fields are also subject to mask control. **The parent field itself must match the mask to be included**, then its child fields are recursively checked against the mask.

```go
type Inner struct {
    A string `json:"a,masks:m1"`
    B string `json:"b,masks:m2"`
}

type Outer struct {
    Inner Inner `json:"inner,masks:m1|m2"`
    Name  string `json:"name"`
}

o := &Outer{Inner: Inner{A: "a", B: "b"}, Name: "test"}
fmjson.Marshal(o, "m1")  // {"inner":{"a":"a"},"name":"test"}
fmjson.Marshal(o, "m2")  // {"inner":{"b":"b"},"name":"test"}
```

#### Embedded (Anonymous) Structs

Embedded struct fields are promoted to the outer struct (following standard library behavior). Masks are applied on the promoted fields directly.

```go
type Base struct {
    ID string `json:"id,masks:m1"`
}
type User struct {
    Base
    Name string `json:"name"`
}

fmjson.Marshal(&User{}, "m1")  // {"id":"","name":""}
```

#### Map Types

Map types have no struct tags, so masks cannot be applied. Maps are always fully serialized.

#### Duplicate Masks

Passing duplicate masks (e.g., `Marshal(s, "m1", "m1")`) returns an error.

### Mask Validation

- Mask must not be an empty string `""`
- Mask must not be a blank string (e.g., `" "`, `"\t"`)
- Mask must only contain characters matching `[a-zA-Z0-9_-]`
- Duplicate masks are not allowed
- Validation failure returns an error

### Tag Validation

If the `masks:` tag in a struct field is malformed (e.g., `masks:abc|||`, `masks:`, empty mask names between delimiters), `Marshal` returns an error.

### Scope

- `Marshal` and `MarshalIndent`: supported with masks
- `Encoder` (stream.go): NOT supported with masks for now
