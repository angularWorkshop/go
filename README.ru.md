# Что дают go vet, покрытие и fuzz-тест

**S08-T24-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/6651bdf4-85e8-4d2b-ba09-b88ae66e01b2) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-24-exercise-01-vet-fuzz-basics) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-24-exercise-01-vet-fuzz-basics) · [English](README.md)

## Что здесь нужно сделать

Меняй только format.go normalize_test.go. Остальной код и модуль предоставлены.

gofmt -w format.go normalize_test.go; go test -count=1 ./...; go vet ./... .

Доверенный супервизор отдельно запускает неизменные тесты на эталоне и мутантах. Его нет в стартере; локальный успех пустого теста не означает принятие. Нативная среда сайта ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `format.go`, `normalize_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `format.go`, `normalize_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Формат не нарушает go vet
- Нормализация идемпотентна на допустимых входах
- Стандартный прогон ограничен фиксированными seed и временем

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-24-exercise-01-vet-fuzz-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-24-exercise-01-vet-fuzz-basics
cd answer-topic-24-exercise-01-vet-fuzz-basics
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
