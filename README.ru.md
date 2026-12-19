# Создать бронирование и проверить пересечение

**S10-T28-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/e93a0191-e828-4194-b210-f59ec892ea88) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-28-exercise-02-booking-rules) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-28-exercise-02-booking-rules) · [English](README.md)

## Что здесь нужно сделать

Добавить CreateBooking, GetBooking, ListBookings и CancelBooking с интервалами [start,end).

Меняйте только lesson.go. Остальные исходники и go.mod предоставлены.

Учебная нативная практика без публикации browser-runner. Не открывайте этот API без авторизации в интернете.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Соседние брони разрешены
- Пересечение активных даёт конфликт
- Повторная отмена идемпотентна и не меняет чужие записи

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-28-exercise-02-booking-rules --single-branch https://github.com/angularWorkshop/go.git answer-topic-28-exercise-02-booking-rules
cd answer-topic-28-exercise-02-booking-rules
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
