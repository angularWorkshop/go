# Описать образ и проверки перед выпуском

**S16-T52-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/ea817e4f-2edb-478c-bf70-b5744662e0ff) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-52-exercise-01-container-and-ci) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-52-exercise-01-container-and-ci) · [English](README.md)

## Что здесь нужно сделать

Эталон предназначен для прохождения проверок и локальной авторской репетиции.

Меняйте только Dockerfile, .dockerignore, ci.sh. Исходники Go, закреплённые зависимости и тесты предоставлены. main.go является ограниченным каталогом PostgreSQL, а не всем защищённым API. Доступны GET /healthz, /readyz и /api/v1/rooms; фильтры и запись бронирований не обещаются.

Локальные команды в подготовленной native-среде: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... Для интеграции DATABASE_URL указывает на временную фикстуру. Отсутствующая инфраструктура означает ошибку, а не пропуск.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `Dockerfile`, `.dockerignore`, `ci.sh`.
- Файлы для чтения и проверки: `app_test.go`, `go.mod`, `integration_test.go`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `Dockerfile`, `.dockerignore`, `ci.sh` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

Стартер компилируется, но нарушает доверенные проверки поставки.

Меняйте только Dockerfile, .dockerignore, ci.sh. Исходники Go, закреплённые зависимости и тесты предоставлены. main.go является ограниченным каталогом PostgreSQL, а не всем защищённым API. Доступны GET /healthz, /readyz и /api/v1/rooms; фильтры и запись бронирований не обещаются.

Локальные команды в подготовленной native-среде: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... Для интеграции DATABASE_URL указывает на временную фикстуру. Отсутствующая инфраструктура означает ошибку, а не пропуск.

## Что сверить в результате

- секреты не попадают в слои образа и аргументы сборки
- среда выполнения запускается не от root
- образ действительно собран выделенной проверкой либо его статус явно помечен как не выполненный

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-52-exercise-01-container-and-ci --single-branch https://github.com/angularWorkshop/go.git answer-topic-52-exercise-01-container-and-ci
cd answer-topic-52-exercise-01-container-and-ci
```

```sh
go version
go build ./...
go test -tags integration -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
