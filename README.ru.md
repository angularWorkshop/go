# Читать через io.Reader и закрывать ресурс вовремя

**S07-T20-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/e03bae4b-9121-476e-9ee4-4344aabc4c7a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-20-exercise-01-reader-writer-defer) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-20-exercise-01-reader-writer-defer) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только io.go. Остальные исходники и проверки предоставлены. Команды: gofmt -w io.go; go test -count=1 ./... . Go 1.27.4, без сети. Файловые проверки создают только собственные временные папки.

Браузерный native-runner для этого проекта ещё не опубликован. Локальное выполнение не является подтверждением работы на сайте.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `io.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `io.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Передаются ошибки чтения и записи
- Превышение лимита обнаружено, а не молча усечено
- Нет defer у неуспешно открытого ресурса

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-20-exercise-01-reader-writer-defer --single-branch https://github.com/angularWorkshop/go.git answer-topic-20-exercise-01-reader-writer-defer
cd answer-topic-20-exercise-01-reader-writer-defer
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
