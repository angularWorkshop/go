# Найти гонку данных и защитить счётчик

**S11-T31-E02 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/3e8dd25b-1b62-4262-aa4a-106009e1777a) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-31-exercise-02-race-and-mutex) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-31-exercise-02-race-and-mutex) · [English](README.md)

## Что здесь нужно сделать

Исправить общий счётчик занятых мест и пройти обычный и race-прогоны.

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

- Итоговое число корректно
- Race-прогон действительно выполнен и чист
- Mutex не копируется после начала использования

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-31-exercise-02-race-and-mutex --single-branch https://github.com/angularWorkshop/go.git answer-topic-31-exercise-02-race-and-mutex
cd answer-topic-31-exercise-02-race-and-mutex
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
