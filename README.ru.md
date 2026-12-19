# Остановить HTTP-сервер и фоновые задачи

**S16-T51-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/46bdc7bb-953e-4697-8a2e-4b5514d43bc1) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-51-exercise-01-graceful-shutdown) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-51-exercise-01-graceful-shutdown) · [English](README.md)

## Что здесь нужно сделать

Это снимок solution урока S16-T51-E01. Редактируй только: main.go. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Это снимок exercise урока S16-T51-E01. Редактируй только: main.go. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

## Что сверить в результате

- активный короткий запрос завершается
- долгая операция ограничена дедлайном остановки
- после остановки не стартует задача из ранее загруженного тела запроса

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-51-exercise-01-graceful-shutdown --single-branch https://github.com/angularWorkshop/go.git answer-topic-51-exercise-01-graceful-shutdown
cd answer-topic-51-exercise-01-graceful-shutdown
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
