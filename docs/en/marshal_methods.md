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
// nil slice prints as empty string with %x
fmt.Printf("%x\n", data)
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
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
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
nu.Scan(uuidV8String)
data, err := nu.MarshalJSON()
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
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
nu.Scan(uuidV8String)
data, err := nu.MarshalText()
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
data := []byte{}
if err := nu.UnmarshalBinary(data); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
uuidV8Binary := []byte{0x01, 0x96, 0x87, 0x27, 0x8c, 0x7e, 0x80, 0x00, 0x87, 0xcb, 0xbd, 0xba, 0x4f, 0x63, 0x4d, 0x9f}
err := nu.UnmarshalBinary(uuidV8Binary)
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

### UnmarshalJSON
Decodes a NullUUID from a Json-encoded string. Accepts `null` for SQL NULL or a valid UUID string. Sets `Valid` based on the input.
```go
var nu uuid.NullUUID
data := []byte(`null`)
if err := nu.UnmarshalJSON(data); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
uuidV8Json := []byte(`"01968727-8c7e-8000-87cb-bdba4f634d9f"`)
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
data := []byte("")
if err := nu.UnmarshalText(data); err != nil {
	fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
// Also accepts "null"
err := nu.UnmarshalText([]byte("null"))
if err != nil {
    fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
uuidV8Text := []byte("01968727-8c7e-8000-87cb-bdba4f634d9f")
err = nu.UnmarshalText(uuidV8Text)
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
Valid: false
Valid: true
UUID: 01968727-8c7e-8000-87cb-bdba4f634d9f
```

## UUID 
### MarshalBinary
Encodes the UUID into its 16-byte binary representation. The zero UUID is encoded as 16 zero bytes.
```go
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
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
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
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
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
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
uuidV8Binary := []byte{0x01, 0x96, 0x87, 0x27, 0x8c, 0x7e, 0x80, 0x00, 0x87, 0xcb, 0xbd, 0xba, 0x4f, 0x63, 0x4d, 0x9f}
err := uu.UnmarshalBinary(uuidV8Binary)
if err != nil {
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
uuidV8Json := []byte(`"01968727-8c7e-8000-87cb-bdba4f634d9f"`)
err := uu.UnmarshalJSON(uuidV8Json)
if err != nil {
    fmt.Println(err)
}
fmt.Println(uu.String())
err = uu.UnmarshalJSON([]byte(`null`))
if err != nil {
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
uuidV8Text := []byte("01968727-8c7e-8000-87cb-bdba4f634d9f")
err := uu.UnmarshalText(uuidV8Text)
if err != nil {
    fmt.Println(err)
}
fmt.Println(uu.String())
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
```
