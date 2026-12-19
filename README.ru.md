# Что описывает go.mod и откуда берутся импорты

**S06-T16-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/9c9d1920-7eca-4e4b-b373-537c416d0ce4) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-16-exercise-01-go-mod) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-16-exercise-01-go-mod) · [English](README.md)

## Что здесь нужно сделать

Меняй catalog/catalog.go и report/report.go. Сохрани go.mod и сигнатуры. Полное условие и примеры находятся в theory.md.

Команды из корня проекта: go test -count=1 ./...; gofmt -w catalog/catalog.go report/report.go. Go 1.27.4; внешних зависимостей нет.

Это подготовленный проект для серверного runner. Его браузерный адаптер ещё не опубликован; локальный прогон автора не означает готовность на сайте.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `catalog/catalog.go`, `report/report.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `catalog/catalog.go`, `report/report.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Все импорты соответствуют module path
- Сборка работает без сети
- go.mod не изменён ради обхода проверки
- Inclusive capacity threshold; preserve order, fields and caller storage.

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-16-exercise-01-go-mod --single-branch https://github.com/angularWorkshop/go.git answer-topic-16-exercise-01-go-mod
cd answer-topic-16-exercise-01-go-mod
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
