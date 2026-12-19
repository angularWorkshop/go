# Мини-проект: каталог комнат в памяти

**S05-T15-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/e1c5cc56-70ee-4df0-9197-325ac9ac247e) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-15-exercise-02-room-catalog) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-15-exercise-02-room-catalog) · [English](README.md)

## Что здесь нужно сделать

Старт сохраняет полученную комнату, выдаёт сохранённые комнаты без копий и считает отсутствующее удаление успехом.

Catalog владеет копиями комнат, а его методы держат правила хранения в одном месте.

Изменяй только main.go. Публичное соглашение: Catalog; (*Catalog).Add(Room) error; (*Catalog).Find(int64) (Room,bool); (*Catalog).List() []Room; (*Catalog).Delete(int64) error.

```text
Cedar cedar true <nil>
1
<nil> 0
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Нулевой catalog работает, Add проверяет комнату и отклоняет повтор ID и NameKey
- Хранилище, Find и List работают с независимыми копиями, List сортируется по NameKey и ID
- Delete сообщает об отсутствующей комнате, освобождает имя и безопасен при nil-получателе

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-15-exercise-02-room-catalog --single-branch https://github.com/angularWorkshop/go.git answer-topic-15-exercise-02-room-catalog
cd answer-topic-15-exercise-02-room-catalog
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
