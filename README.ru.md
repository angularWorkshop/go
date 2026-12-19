# Пройти итоговую матрицу без скрытых пропусков

**S18-T60-E01 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/de27982c-974e-4cb4-ad0f-e35f51124d33) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-60-exercise-01-final-regression) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-60-exercise-01-final-regression) · [English](README.md)

## Что здесь нужно сделать

Это стартовый снимок S18-T60-E01. Редактируемые файлы: regression.go. Предоставленные файлы не изменяйте.

Теория, три подсказки, разбор решения, критерии и доверенные тесты находятся на уровень выше. README.md содержит английскую версию. Не используйте production DSN, реальные ключи или credentials. Это подготовленный учебный код, не публичный runner и не опубликованное приложение.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `regression.go`.
- Файлы для чтения и проверки: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- Каждая обязательная группа реально выполнена
- Все подготовленные критические мутанты отвергнуты
- Не осталось skip для обязательного поведения

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-60-exercise-01-final-regression --single-branch https://github.com/angularWorkshop/go.git lesson-topic-60-exercise-01-final-regression
cd lesson-topic-60-exercise-01-final-regression
```

```sh
go version
go build ./...
```

В этой ветке нет открытых Go-тестов. `go build` проверяет сборку, но не поведение: сверяй результат по сценарию урока. Полный набор проверок не входит в публичный проект.

Проверки целого стенда, релиза, профилирования или отказов требуют окружения из задания. Успешная локальная сборка не подтверждает эти сценарии.
