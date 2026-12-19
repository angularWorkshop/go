# Практикум: исправить тест, который ничего не проверяет

**S08-T24-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/03f8eb4b-c0e2-4c8b-8649-7aac0bc83785) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-24-exercise-02-test-repair-workshop) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-24-exercise-02-test-repair-workshop) · [English](README.md)

## Что здесь нужно сделать

Меняй только catalog_test.go. Остальной код и модуль предоставлены.

gofmt -w catalog_test.go; go test -count=1 ./...; go vet ./... .

Доверенный супервизор отдельно запускает неизменные тесты на эталоне и мутантах. Его нет в стартере; локальный успех пустого теста не означает принятие. Нативная среда сайта ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `catalog_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `catalog_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Эталон зелёный
- Каждый из трёх мутантов красный по своему правилу
- В тестах нет пустых пропущенных проверок

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-24-exercise-02-test-repair-workshop --single-branch https://github.com/angularWorkshop/go.git answer-topic-24-exercise-02-test-repair-workshop
cd answer-topic-24-exercise-02-test-repair-workshop
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
