---
outline: deep
---

# API / Marshal / Методы

::: info **Информация**
На этой странице описана сериализация и десериализация UUID в форматы **Binary**, **Json** и **Text**. Каждый метод работает со всеми версиями UUID — от V1 до V8, включая Null.
:::

## NULLUUID
### MarshalBinary
Пустой слайс устанавливает Valid в false. 16-байтовый слайс устанавливает Valid в true. Любая другая длина возвращает ErrInvalidUUIDLength.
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
Кодирует NullUUID в Json-строку. Для null-значения возвращает `null`.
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
Кодирует NullUUID в каноническую текстовую форму. Для null-значения возвращает `null`.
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
Декодирует NullUUID из 16-байтового бинарного представления. Пустой слайс устанавливает `Valid` в false. Устанавливает Valid в зависимости от входных данных.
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
Декодирует NullUUID из Json-строки. Принимает `null` как SQL NULL или корректную строку UUID.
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
Декодирует NullUUID из канонической текстовой формы. Принимает пустую строку или `null` как SQL NULL.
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
Кодирует UUID в 16-байтовое бинарное представление. Нулевой UUID кодируется как 16 нулевых байтов.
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
Кодирует UUID в Json-строку в стандартном формате 8-4-4-4-12. Нулевой UUID кодируется как `"00000000-0000-0000-0000-000000000000"`.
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
Кодирует UUID в каноническую текстовую форму: 36 символов (32 шестнадцатеричные цифры и 4 дефиса). Нулевой UUID кодируется как `"00000000-0000-0000-0000-000000000000"`.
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
Декодирует UUID из 16-байтового бинарного представления. Возвращает ошибку, если входные данные не ровно 16 байтов.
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
Декодирует UUID из Json-строки. Принимает только форму в кавычках (`"..."`). `null` возвращает `ErrNullUUIDNotAllowed`, так как `UUID` не nullable — используйте NullUUID для nullable UUID.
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
Декодирует UUID из канонической текстовой формы (32 шестнадцатеричные цифры с дефисами). Также принимает формы в фигурных скобках (`{...}`) и без дефисов. Регистронезависимо; возвращает ошибку при неверном формате.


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
