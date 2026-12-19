# Описать нужное поведение, а не весь объект

**S06-T17-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/d3955241-2e77-43d2-a9e5-a8d7b642577f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-17-exercise-01-implicit-interface) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-17-exercise-01-implicit-interface) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только catalog.go. Сохрани go.mod и доверенные тесты. Команды из корня: gofmt -w catalog.go; go test -count=1 ./... . Проект использует Go 1.27.4 без внешних зависимостей.

Браузерный адаптер серверного runner ещё не опубликован. Локальная проверка автора не означает готовность практики на сайте.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `catalog.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Обе реализации подходят без implements
- Вызывающий код не знает внутреннее хранение
- Интерфейс содержит только используемый метод

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-17-exercise-01-implicit-interface --single-branch https://github.com/angularWorkshop/go.git lesson-topic-17-exercise-01-implicit-interface
cd lesson-topic-17-exercise-01-implicit-interface
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
