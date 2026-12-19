# Сделать ожидание и отправку отменяемыми

**S11-T33-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/5111c732-0dae-4ad4-b839-099df245b8a8) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-33-exercise-02-select-and-cancel) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-33-exercise-02-select-and-cancel) · [English](README.md)

## Что здесь нужно сделать

Исправить канал результатов, отправитель которого навсегда зависает после ухода клиента.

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

- После отмены все принадлежащие операции задачи завершаются
- Нет активного вращения
- Дедлайн проверяется с разумным внешним запасом

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-33-exercise-02-select-and-cancel --single-branch https://github.com/angularWorkshop/go.git answer-topic-33-exercise-02-select-and-cancel
cd answer-topic-33-exercise-02-select-and-cancel
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
