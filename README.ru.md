# Отличить живой процесс от готового сервиса

**S16-T50-E02 · Стартовый проект**

[Урок на Edutec](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/49dfb4dc-a4c9-4c03-9154-d68e3269ddfb) · [Задание](https://github.com/angularWorkshop/go/tree/lesson-topic-50-exercise-02-metrics-and-readiness) · [Решение](https://github.com/angularWorkshop/go/tree/answer-topic-50-exercise-02-metrics-and-readiness) · [English](README.md)

## Что здесь нужно сделать

Это снимок exercise урока S16-T50-E02. Редактируй только: main.go. Не меняй go.mod и доверенные тесты.

RoomBook сохраняет положительные int64 ID, целые копейки BYN (priceCents), UTC-интервалы [start,end) и стабильный порядок. Эксплуатационные задания не меняют модель предметной области.

Локальная проверка имеет scope logic-only. PostgreSQL, race, авторизованный browser, изолированная сборка образов и репетиция выпуска требуют отдельных доказательств. Production credentials, Docker socket и deployment не разрешены.

[Исходное условие](TASK.ru.md)

## Карта проекта

- Меняй только: `main.go`.
- Файлы для чтения и проверки: `go.mod`, `lesson_test.go`.
- Версия Go: `1.27.4`. Проверь командой `go version`.

## Что сверить в результате

- недоступная база делает ready=503
- live не зависит от лишних внешних сервисов
- нет метки на каждый путь с произвольным идентификатором

## Запуск и проверки

**Локально:** клонируй именно эту ветку. Встроенный запуск для этого задания не подключён.

```sh
git clone --branch lesson-topic-50-exercise-02-metrics-and-readiness --single-branch https://github.com/angularWorkshop/go.git lesson-topic-50-exercise-02-metrics-and-readiness
cd lesson-topic-50-exercise-02-metrics-and-readiness
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Часть проверок стартера может не пройти до твоей правки. Начни с первого понятного расхождения с условием.

Команда запускает только проверки, которые есть в этой ветке. Она не заменяет закрытые проверки курса.
