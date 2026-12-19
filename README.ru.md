# Обработать очередь без goroutine на каждый элемент

**S12-T34-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/bb3a8a2e-121b-4cfb-9bcf-bd91c6127e56) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-34-exercise-01-bounded-workers) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-34-exercise-01-bounded-workers) · [English](README.md)

## Что здесь нужно сделать

Реализовать обработку отчётов N работниками с сохранением исходного порядка результата.

Меняйте только lesson.go. Остальные исходники, тесты и модуль предоставлены.

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Одновременно работает не больше N
- Все результаты на своих местах
- N<=0 отклоняется без зависания

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-34-exercise-01-bounded-workers --single-branch https://github.com/angularWorkshop/go.git answer-topic-34-exercise-01-bounded-workers
cd answer-topic-34-exercise-01-bounded-workers
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
