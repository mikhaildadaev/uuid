---
outline: deep
---

# API / SQL / Методы

::: info **Информация**
На этой странице описана нативная интеграция с `database/sql` для UUID. Методы `Scan` и `Value` позволяют UUID беспрепятственно работать с базами данных SQL, включая поддержку `NULL` для nullable-колонок.
:::

## NULLUUID
### Scan
Реализует интерфейс `sql.Scanner` для nullable-колонок UUID. Принимает `nil` для SQL NULL или валидную строку/байты UUID. Устанавливает `Valid` в `true,` когда UUID присутствует, и в `false` для NULL.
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
Реализует интерфейс `driver.Valuer` для nullable-колонок UUID. Возвращает `nil`, когда `Valid` равен `false`, или строку UUID, когда `Valid` равен `true`.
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
Реализует интерфейс `sql.Scanner`. Декодирует UUID из значения базы данных — принимает строку, слайс из 16 байтов или более длинный слайс байтов, который трактуется как строковая форма. `nil` (SQL NULL) возвращает `ErrNullUUIDNotAllowed`, потому что `UUID` не является nullable-типом — для nullable-колонок используйте `NullUUID`. Возвращает ошибку, если значение не удаётся разобрать.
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
Реализует интерфейс `driver.Valuer`. Кодирует UUID в значение, пригодное для хранения в базе данных. Всегда возвращает строковую форму UUID, включая нулевой UUID — SQL NULL возвращает только `NullUUID`. Чтобы сохранить NULL, используйте `NullUUID`.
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
