# Собрать образ и репетировать выпуск с откатом

**S18-T59-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/ffb8c90c-0627-4e47-bb54-e6642a7624de) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-59-exercise-02-final-image-release) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-59-exercise-02-final-image-release) · [English](README.md)

## Что здесь нужно сделать

Это стартовый снимок S18-T59-E02. Редактируемые файлы: Dockerfile, release.json. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `Dockerfile`, `release.json`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Контейнер работает non-root
- Откат подтверждён запросами к стенду
- Нет доступа к основному Docker socket из кода ученика

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-59-exercise-02-final-image-release --single-branch https://github.com/angularWorkshop/go.git lesson-topic-59-exercise-02-final-image-release
cd lesson-topic-59-exercise-02-final-image-release
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
