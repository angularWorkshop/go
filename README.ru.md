# Добавить контекст и сохранить причину ошибки

**S06-T18-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/2067a56d-23c5-4d46-8232-fb5f9055f1b4) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-18-exercise-01-wrap-and-inspect) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-18-exercise-01-wrap-and-inspect) · [English](README.md)

## Что здесь нужно сделать

Полное условие: theory.md. Меняй только service.go. Сохрани go.mod и доверенные тесты. Команды: gofmt -w service.go; go test -count=1 ./... . Используется Go 1.27.4 без внешних зависимостей.

Этот native-проект ещё не подключён к браузерному серверному runner на сайте. Локальная проверка не является подтверждением публикации.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `service.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `service.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- errors.Is работает после обёртки
- Контекст содержит ID операции без секретов
- Другие ошибки не становятся not found

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-18-exercise-01-wrap-and-inspect --single-branch https://github.com/angularWorkshop/go.git answer-topic-18-exercise-01-wrap-and-inspect
cd answer-topic-18-exercise-01-wrap-and-inspect
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.
