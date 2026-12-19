# Подменить зависимость и не попасть в typed nil

**S06-T17-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/03b83c5b-8771-497e-aee3-0552f5a27716) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-17-exercise-02-composition-and-nil) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-17-exercise-02-composition-and-nil) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только service.go. Сохрани go.mod и доверенные тесты. Команды из корня: gofmt -w service.go; go test -count=1 ./... . Проект использует Go 1.27.4 без внешних зависимостей.

Браузерный адаптер серверного runner ещё не опубликован. Локальная проверка автора не означает готовность практики на сайте.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `service.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `service.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Невалидная зависимость не вызывает поздний panic
- Тестовый двойник действительно используется
- Нет глобального singleton-хранилища

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-17-exercise-02-composition-and-nil --single-branch https://github.com/angularWorkshop/go.git answer-topic-17-exercise-02-composition-and-nil
cd answer-topic-17-exercise-02-composition-and-nil
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
