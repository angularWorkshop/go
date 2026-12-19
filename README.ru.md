# Выбрать Mutex, RWMutex или atomic по задаче

**S12-T35-E01 · Эталонное решение**

[Урок на Edutec](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/23bc2df0-c6c8-4789-816d-1680b82ddea1) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-35-exercise-01-rwmutex-and-atomic) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-35-exercise-01-rwmutex-and-atomic) · [English](README.md)

## Что здесь нужно сделать

Исправить каталог с конкурентными чтениями и изменениями и отдельный счётчик запросов.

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

- Связанные поля защищены общей секцией
- Снимок списка независим
- Race-прогон чист для чтения и записи

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch answer-topic-35-exercise-01-rwmutex-and-atomic --single-branch https://github.com/angularWorkshop/go.git answer-topic-35-exercise-01-rwmutex-and-atomic
cd answer-topic-35-exercise-01-rwmutex-and-atomic
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

Для `-race` нужен поддерживаемый Go-платформой C-toolchain и включённый CGO.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
