# Экспорт, internal и сборка приложения

**S06-T16-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/60003859-30d6-4e12-ac71-2406a031e823) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-16-exercise-02-package-boundaries) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-16-exercise-02-package-boundaries) · [English](README.md)

## Что здесь нужно сделать

Стартер намеренно содержит цикл импортов и не собирается. Меняй internal/catalog/catalog.go и internal/report/report.go; go.mod, cmd/report/main.go и тесты предоставлены и неизменяемы. Условие в theory.md.

После исправления: go build ./...; go test -count=1 ./...; go run ./cmd/report. Ожидаемый вывод: Rooms: 2, затем Seats: 10, каждая строка завершается переносом. Go 1.27.4, без внешних зависимостей.

Проект подготовлен для серверного runner. Браузерное подключение ещё не опубликовано; локальная проверка автора не означает готовность в приложении.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `internal/catalog/catalog.go`, `internal/report/report.go`.
- Файлы для чтения и проверки: `cmd/report/main.go`, `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `internal/catalog/catalog.go`, `internal/report/report.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Пакеты собираются независимо
- Внутреннее хранение не экспортировано без нужды
- Тест ловит возврат циклической зависимости

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-16-exercise-02-package-boundaries --single-branch https://github.com/angularWorkshop/go.git answer-topic-16-exercise-02-package-boundaries
cd answer-topic-16-exercise-02-package-boundaries
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
