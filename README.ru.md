# Воспроизвести гонку без случайных пауз

**S12-T36-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/d07aefea-6c9d-4c2f-96eb-c04c7333d499) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-36-exercise-02-concurrency-regressions) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-36-exercise-02-concurrency-regressions) · [English](README.md)

## Что здесь нужно сделать

Написать тесты check-then-act, отмены очереди и независимости снимка каталога.

Меняйте только regression_test.go. Остальные исходники, доверенные проверки и модуль предоставлены.

Нужен native Go с CGO и C-компилятором. Локальная проверка не означает публикацию browser-runner. Не заменяйте реальный race detector обычным успешным запуском.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Реализация в эталоне: `regression_test.go`.
- Файлы для чтения и проверки: `go.mod`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Как читать решение

Сравни прежде всего `regression_test.go` с тем же файлом в стартере. Вспомогательные файлы задают границы задачи: их не нужно переписывать, чтобы получить тот же результат.

## Что сверить в результате

- Заданные плохие реализации стабильно красные
- Эталон стабильно зелёный
- Нет Sleep как единственного способа попасть в гонку

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-36-exercise-02-concurrency-regressions --single-branch https://github.com/angularWorkshop/go.git answer-topic-36-exercise-02-concurrency-regressions
cd answer-topic-36-exercise-02-concurrency-regressions
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
