# Отсутствующее значение и нулевое значение

**S05-T14-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/3a03bd0b-c076-43f0-a18a-1edf0b468937) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-14-exercise-02-optional-values) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-14-exercise-02-optional-values) · [English](README.md)

## Что здесь нужно сделать

Старт считает ноль отсутствием, не проверяет цену и возвращает ту же комнату.

Указатель в поле отличает «нет» от «ноль», а проверка до применения делает патч атомарным.

Изменяй только main.go. Публичное соглашение: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).

```text
199 0 8 <nil>
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- nil-поле патча ничего не меняет, а явный ноль применяется как значение
- Оба поля проверяются до применения, при ошибке комната не меняется
- Границы диапазонов соблюдаются, а возвращённая комната независима от входа

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-14-exercise-02-optional-values --single-branch https://github.com/angularWorkshop/go.git answer-topic-14-exercise-02-optional-values
cd answer-topic-14-exercise-02-optional-values
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
