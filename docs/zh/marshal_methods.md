---
outline: deep
---

# API / Marshal / 方法

::: info **关于**
本页记录了 UUID 与 **Binary**、**Json** 和 **Text** 格式之间的序列化和反序列化。每个方法适用于所有 UUID 版本 — V1 至 V8 以及 Null。
:::

## NULLUUID
### MarshalBinary
将 NullUUID 编码为 16 字节的二进制表示。对于 null 值返回 nil。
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
将 NullUUID 编码为 Json 字符串。对于 null 值返回 `null`。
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
将 NullUUID 编码为规范文本形式。对于 null 值返回 `null`。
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
空切片会将 `Valid` 设为 false。16 字节切片会将 `Valid` 设为 true。其他长度返回 `ErrInvalidUUIDLength`。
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
从 Json 编码的字符串中解码 NullUUID。接受 `null` 作为 SQL NULL，或有效的 UUID 字符串。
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
从规范文本形式中解码 NullUUID。接受空字符串或 `null` 作为 SQL NULL。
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
将 UUID 编码为 16 字节的二进制表示。零值 UUID 被编码为 16 个零字节。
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
将 UUID 编码为标准的 8-4-4-4-12 格式 Json 字符串。零值 UUID 被编码为 `"00000000-0000-0000-0000-000000000000"`。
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
将 UUID 编码为规范文本形式：36 个字符（32 个十六进制数字和 4 个连字符）。零值 UUID 被编码为 `"00000000-0000-0000-0000-000000000000"`。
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
从 16 字节的二进制表示中解码 UUID。如果输入长度不是恰好 16 字节，则返回错误。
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
从 Json 编码的字符串中解码 UUID。仅接受带引号的形式（`"..."`）。`null` 返回 `ErrNullUUIDNotAllowed`，因为 `UUID` 不是 nullable — 如需 nullable UUID，请使用 `NullUUID`。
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
从规范文本形式（32 个十六进制数字带连字符）中解码 UUID。同时接受花括号形式（`{...}`）和无连字符形式。不区分大小写；格式无效时返回错误。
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
