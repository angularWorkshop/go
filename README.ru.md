# Как собрать строку отчёта без склейки наугад

**S01-T02-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/a5ca36f2-a7e1-4e33-9b43-018f1260cb85) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-02-exercise-02-formatted-output) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-02-exercise-02-formatted-output) · [English](README.md)

## Что здесь нужно сделать

Это стартовый проект урока S01-T02-E02.

Редактируй main.go в браузерной среде курса. «Запустить» показывает вывод, «Проверить» проверяет контракт урока, «Форматировать» вызывает gofmt. Локальная установка не нужна.

Ожидаемый stdout:

```text
Room Cedar: 8 seats
Total rooms: 8
Free rooms: 5
```

Стартер компилируется, но проходит только 10 из 11 проверок. Эталон проходит все 11.

Меняется только main.go. go.mod и доверенные проверки предоставляет среда.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- В строки отчёта подставляются фактические значения: проверка меняет объявление и ждёт других строк
- В выводе нет диагностических фрагментов вида %! и незакрытых форматов
- Переносы и пробелы соответствуют заданию: ровно три строки, последняя с переносом

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch lesson-topic-02-exercise-02-formatted-output --single-branch https://github.com/angularWorkshop/go.git lesson-topic-02-exercise-02-formatted-output
cd lesson-topic-02-exercise-02-formatted-output
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
