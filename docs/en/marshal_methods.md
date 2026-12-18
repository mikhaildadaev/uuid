---
outline: deep
---

# API / Marshal / Methods

::: info **Info**
This page documents serialization and deserialization of UUIDs to and from **Binary**, **Json**, and **Text** formats. Every marshal/unmarshal method works with all UUID versions — V1 through V8 and Null.
:::

## NULLUUID
### MarshalBinary
Encodes the NullUUID into its 16-byte binary representation. Returns nil for a null value.
```go
var nu uuid.NullUUID
data, err := nu.MarshalBinary()
if err != nil {
    fmt.Println(err)
}
fmt.Printf("%x\n", data)
nu.Scan(uuidV8String)
data, err = nu.MarshalBinary()
if err != nil {
    fmt.Println(err)
}
fmt.Printf("%x\n", data)
```
**Result:**
```text

019687278c7e800087cbbdba4f634d9f
```

### MarshalJSON
Encodes the NullUUID into a Json string. Returns `null` for a null value.
```go
var nu uuid.NullUUID
data, err := nu.MarshalJSON()
if err != nil {
	fmt.Println(err)
}
fmt.Println(string(data))
if err := nu.Scan(uuidV8String); err != nil {
	fmt.Println(err)
}
data, err = nu.MarshalJSON()
if err != nil {
	fmt.Println(err)
}
fmt.Println(string(data))
```
**Result:**
```text
null
"01968727-8c7e-8000-87cb-bdba4f634d9f"
```

### MarshalText
Encodes the NullUUID into its canonical text form. Returns `null` for a null value.
```go
var nu uuid.NullUUID
data, err := nu.MarshalText()
if err != nil {
	fmt.Println(err)
}
fmt.Println(string(data))
nu.Scan(uuidV8String)
data, err = nu.MarshalText()
if err != nil {
	fmt.Println(err)
}
fmt.Println(string(data))
```
**Result:**
```text
null
01968727-8c7e-8000-87cb-bdba4f634d9f
```

### UnmarshalBinary
Decodes a NullUUID from its 16-byte binary representation. An empty slice sets `Valid` to false; a 16-byte slice sets `Valid` to true. Any other length returns `ErrInvalidUUIDLength`.
```go
var nu uuid.NullUUID
if err := nu.UnmarshalBinary(uuidV8Nil); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
if err := nu.UnmarshalBinary(uuidV8Binary); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
```
**Result:**
```text
Valid: false
UUID: 00000000-0000-0000-0000-000000000000
Valid: true
UUID: 01968727-8c7e-8000-87cb-bdba4f634d9f
```

### UnmarshalJSON
Decodes a NullUUID from a Json-encoded string. Accepts `null` for SQL NULL or a valid UUID string. Sets `Valid` based on the input.
```go
var nu uuid.NullUUID
if err := nu.UnmarshalJSON(uuidV8Null); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
err := nu.UnmarshalJSON(uuidV8Json)
if err != nil {
    fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
```
**Result:**
```text
Valid: false
UUID: 00000000-0000-0000-0000-000000000000
Valid: true
UUID: 01968727-8c7e-8000-87cb-bdba4f634d9f
```

### UnmarshalText
Decodes a NullUUID from its canonical text form. Accepts an empty string or `null` for SQL NULL.
```go
var nu uuid.NullUUID
if err := nu.UnmarshalText(uuidV8Nil); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
if err := nu.UnmarshalText(uuidV8Text); err != nil {
    fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
```
**Result:**
```text
Valid: false
UUID: 00000000-0000-0000-0000-000000000000
Valid: true
UUID: 01968727-8c7e-8000-87cb-bdba4f634d9f
```

## UUID 
### MarshalBinary
Encodes the UUID into its 16-byte binary representation. The zero UUID is encoded as 16 zero bytes.
```go
uu, err := uuid.Parse(uuidV8String)
if err != nil {
    fmt.Println(err)
}
data, err := uu.MarshalBinary()
if err != nil {
    fmt.Println(err)
}
fmt.Printf("%x\n", data)
```
**Result:**
```text
019687278c7e800087cbbdba4f634d9f
```

### MarshalJSON
Encodes the UUID into a Json string in the standard 8-4-4-4-12 format. The zero UUID is encoded as `"00000000-0000-0000-0000-000000000000"`.
```go
uu, err := uuid.Parse(uuidV8String)
if err != nil {
    fmt.Println(err)
}
data, err := uu.MarshalJSON()
if err != nil {
    fmt.Println(err)
}
fmt.Println(string(data))
var zero uuid.UUID
data, err = zero.MarshalJSON()
if err != nil {
    fmt.Println(err)
}
fmt.Println(string(data))
```
**Result:**
```text
"01968727-8c7e-8000-87cb-bdba4f634d9f"
"00000000-0000-0000-0000-000000000000"
```

### MarshalText
Encodes the UUID into its canonical text form: 36 characters (32 hex digits and 4 hyphens). The zero UUID is encoded as `"00000000-0000-0000-0000-000000000000"`.
```go
uu, err := uuid.Parse(uuidV8String)
if err != nil {
    fmt.Println(err)
}
data, err := uu.MarshalText()
if err != nil {
    fmt.Println(err)
}
fmt.Println(string(data))
var zero uuid.UUID
data, err = zero.MarshalText()
if err != nil {
    fmt.Println(err)
}
fmt.Println(string(data))
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
00000000-0000-0000-0000-000000000000
```

### UnmarshalBinary
Decodes a UUID from its 16-byte binary representation. An error is returned if the input is not exactly 16 bytes long.
```go
var uu uuid.UUID
if err := uu.UnmarshalBinary(uuidV8Binary); err != nil {
	fmt.Println(err)
}
fmt.Println(uu.String())
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
```

### UnmarshalJSON
Decodes a UUID from a Json-encoded string. Accepts only quoted form (`"..."`). `null` returns `ErrNullUUIDNotAllowed` because `UUID` is not nullable — use `NullUUID` for nullable UUIDs.
```go
var uu uuid.UUID
if err := uu.UnmarshalJSON(uuidV8Json); err != nil {
	fmt.Println(err)
}
fmt.Println(uu.String())
if err := uu.UnmarshalJSON(uuidV8Null); err != nil {
	fmt.Println(err)
}
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
null UUID not allowed
```

### UnmarshalText
Decodes a UUID from its canonical text form (32 hex digits with hyphens). Accepts braced (`{...}`) and hyphenless forms as well. Case-insensitive; returns an error if the format is invalid.
```go
var uu uuid.UUID
if err := uu.UnmarshalText(uuidV8Text); err != nil {
    fmt.Println(err)
}
fmt.Println(uu.String())
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
```
