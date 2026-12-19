# Написать тест и прочитать причину падения

**S08-T22-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/2e30b0b1-5a18-4f49-a883-cafcdc429d74) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-22-exercise-01-testing-basics) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-22-exercise-01-testing-basics) · [English](README.md)

## Что здесь нужно сделать

Редактируй только price_test.go. Рабочий код предоставлен. Начни с theory.md. gofmt -w price_test.go; go test -count=1 ./... .

Пустые тесты могут дать локальный зелёный запуск, но не принятие задания. Отдельная доверенная проверка запускает неизменные тесты на правильной и ошибочных реализациях. Она не входит в стартовый проект. Нативная браузерная среда раздела ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `price_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `price_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Тест проходит на эталоне
- Падает на заданной ошибочной реализации
- Ошибка содержит фактическое и ожидаемое значения

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-22-exercise-01-testing-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-22-exercise-01-testing-basics
cd answer-topic-22-exercise-01-testing-basics
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
