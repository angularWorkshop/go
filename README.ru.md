# Убрать повторы, сохранив исходный порядок

**S04-T11-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/8f6174cb-a915-4871-8d3f-6bc783ba4af9) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-11-exercise-02-deduplicate-names) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-11-exercise-02-deduplicate-names) · [English](README.md)

## Что здесь нужно сделать

Старт возвращает входной срез целиком: повторы остаются, а изменение результата меняет вход.

Ключ служит для сравнения, а печатается первое написанное имя.

Изменяй только main.go. Публичное соглашение: UniqueNames(values []string) []string.

```text
["Cedar" "СОСНА"]
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Повторы объединяются по регистронезависимому ключу
- Сохраняется первое обрезанное написание и исходные данные
- Пустые имена отбрасываются, результат ненулевой

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-11-exercise-02-deduplicate-names --single-branch https://github.com/angularWorkshop/go.git answer-topic-11-exercise-02-deduplicate-names
cd answer-topic-11-exercise-02-deduplicate-names
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
