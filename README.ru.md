# Заменить параллельные списки структурой Room

**S05-T13-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/d9e2b387-7533-4950-affb-0af5c69ff26a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-13-exercise-01-room-struct) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-13-exercise-01-room-struct) · [English](README.md)

## Что здесь нужно сделать

Старт принимает любую комнату в FilterRooms, не проверяет диапазоны в NewRoom и теряет NameKey.

Комната — значение с именованными полями, а проверка решает, имеет ли смысл это значение.

Изменяй только main.go. Публичное соглашение: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.

```text
Cedar cedar 8 199 <nil>
1
```

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- FilterRooms оставляет комнаты с вместимостью не меньше порога в исходном порядке и даёт ненулевой срез
- NewRoom нормализует имя, проверяет диапазоны и при ошибке возвращает нулевую комнату
- Комната описывается именованными полями, а нулевая комната читается нулями

## Запуск и проверки

**В браузере:** открой практику в уроке. В терминале редактора `npm run run` запускает код, `npm test` проверяет задание, а `npm run format` форматирует Go-файл. Node.js для этого на компьютер ставить не нужно.

```sh
git clone --branch answer-topic-13-exercise-01-room-struct --single-branch https://github.com/angularWorkshop/go.git answer-topic-13-exercise-01-room-struct
cd answer-topic-13-exercise-01-room-struct
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
