# Проверить и добавить бронь как одну операцию

**S12-T36-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/ddaae19f-37f9-42c2-a4b4-197e6e85f43c) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-36-exercise-01-atomic-memory-booking) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-36-exercise-01-atomic-memory-booking) · [English](README.md)

## Что здесь нужно сделать

Исправить конкурентный MemoryRepository: два пересекающихся бронирования не должны оба пройти.

Меняйте только lesson.go. Остальные исходники, доверенные проверки и модуль предоставлены.

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `lesson.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`, `main.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `lesson.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Из двух конфликтующих запросов успешен максимум один
- Соседние интервалы допустимы
- Race-прогон чист

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-36-exercise-01-atomic-memory-booking --single-branch https://github.com/angularWorkshop/go.git answer-topic-36-exercise-01-atomic-memory-booking
cd answer-topic-36-exercise-01-atomic-memory-booking
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
