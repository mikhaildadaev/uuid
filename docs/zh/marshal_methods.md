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
将 NullUUID 编码为 Json 字符串。对于 null 值返回 `null`。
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
将 NullUUID 编码为规范文本形式。对于 null 值返回 `null`。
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
空切片会将 `Valid` 设为 false。16 字节切片会将 `Valid` 设为 true。其他长度返回 `ErrInvalidUUIDLength`。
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
从 Json 编码的字符串中解码 NullUUID。接受 `null` 作为 SQL NULL，或有效的 UUID 字符串。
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
从规范文本形式中解码 NullUUID。接受空字符串或 `null` 作为 SQL NULL。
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
将 UUID 编码为 16 字节的二进制表示。零值 UUID 被编码为 16 个零字节。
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
将 UUID 编码为标准的 8-4-4-4-12 格式 Json 字符串。零值 UUID 被编码为 `"00000000-0000-0000-0000-000000000000"`。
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
将 UUID 编码为规范文本形式：36 个字符（32 个十六进制数字和 4 个连字符）。零值 UUID 被编码为 `"00000000-0000-0000-0000-000000000000"`。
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
从 16 字节的二进制表示中解码 UUID。如果输入长度不是恰好 16 字节，则返回错误。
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
从 Json 编码的字符串中解码 UUID。仅接受带引号的形式（`"..."`）。`null` 返回 `ErrNullUUIDNotAllowed`，因为 `UUID` 不是 nullable — 如需 nullable UUID，请使用 `NullUUID`。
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
从规范文本形式（32 个十六进制数字带连字符）中解码 UUID。同时接受花括号形式（`{...}`）和无连字符形式。不区分大小写；格式无效时返回错误。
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
