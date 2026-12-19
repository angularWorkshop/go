# Сохранить файл без выхода за рабочую папку

**S07-T20-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/c87db6d1-e587-4e64-99cd-9bf2ad48b717) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-20-exercise-02-safe-files) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-20-exercise-02-safe-files) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только files.go. Остальные исходники и проверки предоставлены. Команды: gofmt -w files.go; go test -count=1 ./... . Go 1.27.4, без сети. Файловые проверки создают только собственные временные папки.

Браузерный native-runner для этого проекта ещё не опубликован. Локальное выполнение не является подтверждением работы на сайте.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `files.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Путь ../ и абсолютный путь отклоняются
- Файл с плохим JSON не портит прежний каталог
- Все файлы создаются только в временной папке job

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-20-exercise-02-safe-files --single-branch https://github.com/angularWorkshop/go.git lesson-topic-20-exercise-02-safe-files
cd lesson-topic-20-exercise-02-safe-files
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
