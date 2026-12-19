# Проверить файл, ошибку и отсутствие утечки состояния

**S08-T23-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/6ffe5332-52b8-41d0-983e-8fd2a4649d65) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-23-exercise-02-files-and-errors-tests) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-23-exercise-02-files-and-errors-tests) · [English](README.md)

## Что здесь нужно сделать

Меняй только import_test.go. Рабочий код и модуль неизменны.

gofmt -w import_test.go; go test -count=1 ./... .

Доверенная оценка хранится отдельно: она запускает неизменные тесты на правильном коде и мутантах. Пустые тесты не означают принятие. Нативная браузерная среда ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `import_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `import_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Тесты не пишут в реальные папки пользователя
- Старое состояние не портится после отказа
- Нет зависимости от порядка тестов

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-23-exercise-02-files-and-errors-tests --single-branch https://github.com/angularWorkshop/go.git answer-topic-23-exercise-02-files-and-errors-tests
cd answer-topic-23-exercise-02-files-and-errors-tests
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
