# Разобрать дату и сравнить интервалы без строковых трюков

**S07-T21-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/936c8390-4cd1-4ce5-a1c5-09abdc96cbb0) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-21-exercise-01-time-intervals) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-21-exercise-01-time-intervals) · [English](README.md)

## Что здесь нужно сделать

Меняй только interval.go; остальные файлы предоставлены. Команды: gofmt -w interval.go; go test -count=1 ./... . Go 1.27.4, без внешних зависимостей.

Проект проверен локально нативным Go. Браузерная среда этого раздела пока не опубликована. Доверенные тесты хранятся отдельно и подключаются проверяющей средой; отсутствие тестов в стартовом проекте не означает прохождение задания.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `interval.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- start должен быть раньше end
- Соседние интервалы не пересекаются
- Одинаковые моменты с разными UTC-смещениями сравниваются одинаково

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-21-exercise-01-time-intervals --single-branch https://github.com/angularWorkshop/go.git lesson-topic-21-exercise-01-time-intervals
cd lesson-topic-21-exercise-01-time-intervals
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
