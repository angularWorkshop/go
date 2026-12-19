# Проверить владельца, отзыв и плохие входы

**S18-T58-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/4f442123-0fcd-414a-a81c-4477a9dd5c54) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-58-exercise-02-final-auth-security) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-58-exercise-02-final-auth-security) · [English](README.md)

## Что здесь нужно сделать

Это эталонный снимок S18-T58-E02. Редактируемые файлы: security.go, auth.go, http.go, booking.go. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `security.go`, `auth.go`, `http.go`, `booking.go`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `security.go`, `auth.go`, `http.go`, `booking.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Это стартовый снимок S18-T58-E02. Редактируемые файлы: security.go, auth.go, http.go, booking.go. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

## Что сверить в результате

- Чужая бронь недоступна
- Потомок токена после logout отвергнут
- Большой и лишний JSON не проходят

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-58-exercise-02-final-auth-security --single-branch https://github.com/angularWorkshop/go.git answer-topic-58-exercise-02-final-auth-security
cd answer-topic-58-exercise-02-final-auth-security
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
