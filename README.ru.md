# Не отправить секрет в Git, ответ или лог

**S16-T49-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/cf32b4aa-9a78-4b1d-995d-36bbed0e8be0) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-49-exercise-02-secrets-and-logs) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-49-exercise-02-secrets-and-logs) · [English](README.md)

## Что здесь нужно сделать

Это снимок solution урока S16-T49-E02. Редактируй только: main.go, .env.example. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `main.go`, `.env.example`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `main.go`, `.env.example` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Это снимок exercise урока S16-T49-E02. Редактируй только: main.go, .env.example. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

## Что сверить в результате

- Отчёт маскирует пароль базы, ключ доступа и refresh-токен
- .env.example содержит только явно нерабочие значения
- Действие при раскрытии описывает отзыв и ротацию значения

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-49-exercise-02-secrets-and-logs --single-branch https://github.com/angularWorkshop/go.git answer-topic-49-exercise-02-secrets-and-logs
cd answer-topic-49-exercise-02-secrets-and-logs
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
