# Junior_go — примеры на Go

В репозитории лежат небольшие самодостаточные примеры по базовым темам Go:

- ООП-подход в Go (struct/методы/композиция) и интерфейсы
- Передача параметров (value vs pointer)
- Типы данных (строки, слайсы, `append`, `int32/int64`, `map`)
- Асинхронность (goroutine + ожидание)
- Каналы
- Контексты (`context`)

## Требования

- Go 1.22+ (проект использует `go.mod` с `go 1.22`)

## Запуск примеров

Каждый файл можно запускать отдельно:

```bash
go run ./examples/01_oop_and_interfaces.go
go run ./examples/02_parameters.go
go run ./examples/03_data_types.go
go run ./examples/04_async_goroutines.go
go run ./examples/05_channels.go
go run ./examples/06_contexts.go
```

## Список файлов

- `examples/01_oop_and_interfaces.go` — ООП в Go + интерфейсы
- `examples/02_parameters.go` — передача параметров
- `examples/03_data_types.go` — типы данных
- `examples/04_async_goroutines.go` — асинхронность (goroutine)
- `examples/05_channels.go` — каналы
- `examples/06_contexts.go` — контексты

