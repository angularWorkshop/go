# Разобрать требования и спланировать проверяемый результат

**S18-T57-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/99ac2347-c1b8-49f5-83d8-108a42f62f72) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-57-exercise-01-final-contract) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-57-exercise-01-final-contract) · [English](README.md)

## Что здесь нужно сделать

Это стартовый снимок S18-T57-E01. Редактируемые файлы: contract.go. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `contract.go`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Каждый обязательный endpoint описан
- Доменные ошибки имеют статусы
- Ни одно правило курса не заменено более удобным

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-57-exercise-01-final-contract --single-branch https://github.com/angularWorkshop/go.git lesson-topic-57-exercise-01-final-contract
cd lesson-topic-57-exercise-01-final-contract
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
