# Подготовить выпуск, проверку и откат

**S16-T52-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/100c0b85-6805-4c38-907a-145a0fdcafeb) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-52-exercise-02-release-and-rollback) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-52-exercise-02-release-and-rollback) · [English](README.md)

## Что здесь нужно сделать

Эталон предназначен для прохождения проверок и локальной авторской репетиции.

Меняйте только release-plan.json, expand.sql. Исходники Go, закреплённые зависимости и тесты предоставлены. main.go является ограниченным каталогом PostgreSQL, а не всем защищённым API. Доступны GET /healthz, /readyz и /api/v1/rooms; фильтры и запись бронирований не обещаются.

Локальные команды в подготовленной native-среде: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... Для интеграции DATABASE_URL указывает на временную фикстуру. Отсутствующая инфраструктура означает ошибку, а не пропуск.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `release-plan.json`, `expand.sql`.
- Файлы для чтения и проверки: `app_test.go`, `Dockerfile`, `go.mod`, `integration_test.go`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `release-plan.json`, `expand.sql` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Стартер компилируется, но нарушает доверенные проверки поставки.

Меняйте только release-plan.json, expand.sql. Исходники Go, закреплённые зависимости и тесты предоставлены. main.go является ограниченным каталогом PostgreSQL, а не всем защищённым API. Доступны GET /healthz, /readyz и /api/v1/rooms; фильтры и запись бронирований не обещаются.

Локальные команды в подготовленной native-среде: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... Для интеграции DATABASE_URL указывает на временную фикстуру. Отсутствующая инфраструктура означает ошибку, а не пропуск.

## Что сверить в результате

- предыдущая версия восстановлена на стенде
- миграция совместима с выбранным откатом
- отчёт содержит команды и наблюдаемые результаты, а не только обещания

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-52-exercise-02-release-and-rollback --single-branch https://github.com/angularWorkshop/go.git answer-topic-52-exercise-02-release-and-rollback
cd answer-topic-52-exercise-02-release-and-rollback
```

```sh
go version
go build ./...
go test -tags integration -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
