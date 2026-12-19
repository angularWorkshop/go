# Превратить Room в JSON и обратно

**S07-T19-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/cde2f8db-6fdd-4037-a143-f2a71fb3dfa9) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-19-exercise-01-json-encoding) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-19-exercise-01-json-encoding) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только room.go. Остальные исходники, go.mod и тесты предоставлены. Команды: gofmt -w room.go; go test -count=1 ./... . Go 1.27.4, без внешних зависимостей.

Native-проект ещё не подключён к браузерной среде на сайте. Локальная проверка не означает публикацию.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `room.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `room.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Имена JSON-полей совпадают с контрактом
- Невалидный JSON даёт ошибку
- Строка вместо числа не принимается

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-19-exercise-01-json-encoding --single-branch https://github.com/angularWorkshop/go.git answer-topic-19-exercise-01-json-encoding
cd answer-topic-19-exercise-01-json-encoding
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
