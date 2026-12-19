# Вернуть ошибку поля без разбора её текста

**S06-T18-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/cc1e8d4c-cd42-496f-a8c4-7c326950795a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-18-exercise-02-typed-errors) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-18-exercise-02-typed-errors) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только validation.go. Сохрани go.mod и доверенные тесты. Команды: gofmt -w validation.go; go test -count=1 ./... . Используется Go 1.27.4 без внешних зависимостей.

Этот native-проект ещё не подключён к браузерному серверному runner на сайте. Локальная проверка не является подтверждением публикации.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `validation.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `validation.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- errors.As извлекает поле
- Неизвестная ошибка не раскрывает внутренние детали
- Ошибки разных полей не смешиваются

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-18-exercise-02-typed-errors --single-branch https://github.com/angularWorkshop/go.git answer-topic-18-exercise-02-typed-errors
cd answer-topic-18-exercise-02-typed-errors
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
