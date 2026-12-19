# Доказать целостность бронирований и миграций

**S18-T58-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/fd34e3ee-ae5a-4690-b461-355e3f5ba9e6) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-58-exercise-01-final-booking-consistency) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-58-exercise-01-final-booking-consistency) · [English](README.md)

## Что здесь нужно сделать

Это стартовый снимок S18-T58-E01. Редактируемые файлы: booking.go, schema.sql. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `booking.go`, `schema.sql`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Успешна максимум одна конфликтующая бронь
- Таблицы не содержат частичных записей
- Повторный прогон миграций безопасен

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-58-exercise-01-final-booking-consistency --single-branch https://github.com/angularWorkshop/go.git lesson-topic-58-exercise-01-final-booking-consistency
cd lesson-topic-58-exercise-01-final-booking-consistency
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
