# Передать результат через канал и не зависнуть

**S11-T32-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/57b48279-6cce-4e3e-9aab-5897a09a9255) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-32-exercise-01-channel-basics) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-32-exercise-01-channel-basics) · [English](README.md)

## Что здесь нужно сделать

Получить результаты двух независимых задач через каналы с явным завершением.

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

- Оба результата получены
- Нет отправки без принимающей стороны
- Зависание обнаруживается внешним timeout теста

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-32-exercise-01-channel-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-32-exercise-01-channel-basics
cd answer-topic-32-exercise-01-channel-basics
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
