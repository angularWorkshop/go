# Первый запуск: main.go, компиляция и проверка результата

**S01-T01-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/537b9ad1-d428-4615-a2ed-bdfad1a4c3fd) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-01-exercise-01-first-run) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-01-exercise-01-first-run) · [English](README.md)

## Что здесь нужно сделать

Главное здесь не сам `fmt.Println`, а договор о выводе: проверка сравнивает строки, их порядок и перенос в конце.

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

В эталоне `main` печатает три строки в нужном порядке. Количество вызовов `fmt.Println` не проверяется: важен результат в stdout.

## Что сверить в результате

- Сначала запусти стартер без изменений и сравни его вывод с образцом.
- После правки должны быть ровно три строки: `Hello, Go!`, `Rooms: 3`, `Available: 2`. Последняя строка заканчивается переносом.
- `npm run run` показывает вывод, а `npm test` проверяет контракт. Успешный запуск сам по себе не означает, что результат правильный.

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-01-exercise-01-first-run --single-branch https://github.com/angularWorkshop/go.git answer-topic-01-exercise-01-first-run
cd answer-topic-01-exercise-01-first-run
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

[Исходное условие](TASK.ru.md)
