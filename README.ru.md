# Дождаться нескольких goroutine через WaitGroup

**S11-T31-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/4e0653e2-4798-4f8b-a7d3-d4d76455182e) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-31-exercise-01-goroutines-waitgroup) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-31-exercise-01-goroutines-waitgroup) · [English](README.md)

## Что здесь нужно сделать

Параллельно рассчитать несколько независимых отчётов и дождаться каждого без time.Sleep.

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

- Каждая работа завершена
- Нет преждевременного возврата
- Проверка не зависит от порядка планирования goroutine

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-31-exercise-01-goroutines-waitgroup --single-branch https://github.com/angularWorkshop/go.git answer-topic-31-exercise-01-goroutines-waitgroup
cd answer-topic-31-exercise-01-goroutines-waitgroup
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
