# Ограничить внешний ресурс и выполнить инициализацию один раз

**S12-T35-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/ea51df50-e250-4e6c-aacc-7dd5903631e3) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-35-exercise-02-once-and-semaphore) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-35-exercise-02-once-and-semaphore) · [English](README.md)

## Что здесь нужно сделать

Добавить семафор запросов к upstream и безопасную однократную подготовку неизменяемого справочника.

Меняйте только lesson.go. Остальные исходники, тесты и модуль предоставлены.

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Предел одновременных обращений соблюдён
- Отмена не расходует разрешение
- Ошибка не вызывает повторную скрытую инициализацию без контракта

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-35-exercise-02-once-and-semaphore --single-branch https://github.com/angularWorkshop/go.git lesson-topic-35-exercise-02-once-and-semaphore
cd lesson-topic-35-exercise-02-once-and-semaphore
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
