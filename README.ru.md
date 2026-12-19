# Проверить границы табличными тестами

**S08-T22-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/44f1112e-cd75-4205-aa95-e6df228f7b38) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-22-exercise-02-table-tests) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-22-exercise-02-table-tests) · [English](README.md)

## Что здесь нужно сделать

Редактируй только interval_test.go. Рабочий код предоставлен. Начни с theory.md. gofmt -w interval_test.go; go test -count=1 ./... .

Пустые тесты могут дать локальный зелёный запуск, но не принятие задания. Отдельная доверенная проверка запускает неизменные тесты на правильной и ошибочных реализациях. Она не входит в стартовый проект. Нативная браузерная среда раздела ещё не опубликована.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `interval_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Все четыре вида отношений проверены
- Порядок запуска не влияет на результат
- Изменение условия границы на <= ловится тестом

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-22-exercise-02-table-tests --single-branch https://github.com/angularWorkshop/go.git lesson-topic-22-exercise-02-table-tests
cd lesson-topic-22-exercise-02-table-tests
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
