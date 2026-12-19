# Форматирование и первая ошибка компиляции

**S01-T01-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/4b0f7804-e274-4640-8ffe-1ad8f37a26a6) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-01-exercise-02-format-and-build) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-01-exercise-02-format-and-build) · [English](README.md)

## Что здесь нужно сделать

В этом задании полезно увидеть разницу между ошибкой разбора исходника и неверным выводом программы: пока синтаксис не исправлен, до запуска дело не доходит.

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

В решении исправлено объявление `main`, а значения в отчёте сохранены. Форматирование проверяй после исправления синтаксиса.

## Что сверить в результате

- Запусти стартер и найди первую диагностику компилятора в `main.go`.
- Исправь синтаксис, не меняя трёх строк отчёта.
- После исправления запусти `npm run format`, затем `npm run run` и `npm test`.

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-01-exercise-02-format-and-build --single-branch https://github.com/angularWorkshop/go.git answer-topic-01-exercise-02-format-and-build
cd answer-topic-01-exercise-02-format-and-build
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

[Исходное условие](TASK.ru.md)
