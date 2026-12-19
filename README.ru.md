# Проект: консольный каталог с импортом и отчётом

**S07-T21-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/215e0fc3-2b15-49dc-9de5-c0b17ce17460) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-21-exercise-02-catalog-cli) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-21-exercise-02-catalog-cli) · [English](README.md)

## Что здесь нужно сделать

Меняй только cli.go; остальные файлы предоставлены. Команды: gofmt -w cli.go; go test -count=1 ./... . Go 1.27.4, без внешних зависимостей.

Проект проверен локально нативным Go. Браузерная среда этого раздела пока не опубликована. Доверенные тесты хранятся отдельно и подключаются проверяющей средой; отсутствие тестов в стартовом проекте не означает прохождение задания.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `cli.go`.
- Файлы для чтения и проверки: `cmd/roombook/main.go`, `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Для успешной команды exit 0
- Ошибки идут в stderr с ненулевым exit
- CLI использует уже написанные функции, а не их копии

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-21-exercise-02-catalog-cli --single-branch https://github.com/angularWorkshop/go.git lesson-topic-21-exercise-02-catalog-cli
cd lesson-topic-21-exercise-02-catalog-cli
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
