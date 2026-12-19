# Собрать сервис, репозитории и HTTP-границы

**S18-T57-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/535cbfea-bd99-4ea1-95ed-77320cfe53d8) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-57-exercise-02-final-wiring) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-57-exercise-02-final-wiring) · [English](README.md)

## Что здесь нужно сделать

Это стартовый снимок S18-T57-E02. Редактируемые файлы: wire.go. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `wire.go`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Используется PostgreSQL, а не фейк
- Нет циклов импортов
- Комплект endpoint-контрактов действительно запущен

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-57-exercise-02-final-wiring --single-branch https://github.com/angularWorkshop/go.git lesson-topic-57-exercise-02-final-wiring
cd lesson-topic-57-exercise-02-final-wiring
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
