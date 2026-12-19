# Вернуть значение и признак наличия

**S03-T07-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/2f7e0508-3120-4489-b55f-a5b61280c63f) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-07-exercise-02-multiple-results) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-07-exercise-02-multiple-results) · [English](README.md)

## Что здесь нужно сделать

Один из допустимых эталонов.

Нулевая цена отличается от отсутствия по возвращённому флагу.

Меняй только main.go. Публичное соглашение: PriceFor(code string) (int64, bool).

```text
CEDAR: 1299 true
ELM: 0 true
UNKNOWN: 0 false
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Собирающийся старт с незавершённой логикой.

Нулевая цена отличается от отсутствия по возвращённому флагу.

Меняй только main.go. Публичное соглашение: PriceFor(code string) (int64, bool).

```text
CEDAR: 1299 true
ELM: 0 true
UNKNOWN: 0 false
```

## Что сверить в результате

- Неизвестный код даёт ok=false
- Нулевая цена может существовать с ok=true
- Регистр кода обрабатывается по явному условию

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-07-exercise-02-multiple-results --single-branch https://github.com/angularWorkshop/go.git answer-topic-07-exercise-02-multiple-results
cd answer-topic-07-exercise-02-multiple-results
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
