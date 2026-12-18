---
outline: deep
---

# API / SQL / 方法

::: info **关于**
本页记录了 UUID 的原生 `database/sql` 集成。`Scan` 和 `Value` 方法使 UUID 能够与 SQL 数据库无缝协作，包括对可空列的 `NULL` 支持。
:::

## NULLUUID
### Scan
为可空 UUID 列实现 `sql.Scanner` 接口。接受 `nil` 表示 SQL NULL，或有效的 UUID 字符串/字节。当 UUID 存在时将 `Valid` 设置为 `true`，为 NULL 时设置为 `false`。
```go
var nu uuid.NullUUID
if err := nu.Scan(nil); err != nil {
    fmt.Println(err)
}
fmt.Println("Valid:", nu.Valid)
fmt.Println("UUID:", nu.UUID)
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
if err := nu.Scan(uuidV8String); err != nil {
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

### Value
为可空 UUID 列实现 `driver.Valuer` 接口。当 `Valid` 为 `false` 时返回 `nil`，当 `Valid` 为 `true` 时返回 UUID 字符串。
```go
var nu uuid.NullUUID
value, _ := nu.Value()
fmt.Println(value)
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
if err := nu.Scan(uuidV8String); err != nil {
    fmt.Println(err)
}
value, _ = nu.Value()
fmt.Println(value)
```
**Result:**
```text
<nil>
01968727-8c7e-8000-87cb-bdba4f634d9f
```

## UUID
### Scan
实现 `sql.Scanner` 接口。从数据库值中解码 UUID —— 接受字符串、16 字节的字节切片，或将更长的字节切片视为字符串形式处理。`nil`（SQL NULL）会返回 `ErrNullUUIDNotAllowed`，因为 `UUID` 不是可空类型 —— 对于可空列请使用 `NullUUID`。如果值无法解析，则返回错误。
```go
var uu uuid.UUID
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
err := uu.Scan(uuidV8String)
if err != nil {
    fmt.Println(err)
}
fmt.Println(uu.String())
err = uu.Scan(nil)
if err != nil {
    fmt.Println(err)
}
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
null UUID not allowed
```

### Value
实现 `driver.Valuer` 接口。将 UUID 编码为适合存储在数据库中的值。始终返回 UUID 的字符串形式，包括零值 UUID —— SQL NULL 仅由 `NullUUID` 产生。如需存储 NULL，请使用 `NullUUID`。
```go
uuidV8String := "01968727-8c7e-8000-87cb-bdba4f634d9f"
uu, err := uuid.Parse(uuidV8String)
if err != nil {
    fmt.Println(err)
}
value, err := uu.Value()
if err != nil {
    fmt.Println(err)
}
fmt.Println(value)
var zero uuid.UUID
value, err = zero.Value()
if err != nil {
    fmt.Println(err)
}
fmt.Println(value)
```
**Result:**
```text
01968727-8c7e-8000-87cb-bdba4f634d9f
00000000-0000-0000-0000-000000000000
```
