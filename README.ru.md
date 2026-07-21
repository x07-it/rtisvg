# Report Table Image (SVG)

`rtisvg` — небольшой самостоятельный Go-модуль, который выполняет подготовленный разработчиком SQL-запрос, подставляет полученные строки в SVG-шаблон и возвращает одновременно SVG и PNG.

**Made with ❤️ by [Xenon007](https://github.com/Xenon007) for [X07.IT](https://x07.it).**

## Основные свойства

- модуль: `github.com/x07-it/rtisvg`;
- принимает уже открытый `*sql.DB`;
- не выбирает SQLite-драйвер и не открывает соединение сам;
- поддерживает произвольное количество столбцов;
- принимает `SELECT` и необязательные `Args`;
- работает с `fs.FS`, `embed.FS` и обычным SVG-файлом;
- использует SVG как Go-template;
- возвращает `PNG`, `SVG`, размеры и количество строк/столбцов;
- PNG-рендер полностью на Go, без Chromium, ImageMagick и CGO;
- по умолчанию включает SQLite `PRAGMA query_only = ON` на выделенном соединении.

## Пример

```go
result, err := rtisvg.Render(ctx, db, rtisvg.Request{
    Query: `
        SELECT position, participant, score, category, event_date
        FROM daily_report
        WHERE category = ?
        ORDER BY position
    `,
    Args: []any{"junior"},
    Headers: []string{
        "№", "Участник", "Баллы", "Категория", "Дата",
    },
    Template: rtisvg.Template{
        FS:   templates,
        Path: "templates/report.svg",
    },
    Data: map[string]any{
        "Title": "Результаты соревнований",
    },
    PNG: rtisvg.PNGOptions{
        Scale:      2,
        Background: "#ffffff",
    },
})
```

Для Telegram обычно достаточно:

```go
image := bytes.NewReader(result.PNG)
```

Конкретный метод отправки зависит от используемой Telegram-библиотеки.

## Безопасность

Модуль не превращает произвольный SQL в безопасный. Запрос задаёт разработчик приложения, а пользовательские значения передаются только через placeholders и `Request.Args`.

Нельзя принимать сырой SQL из Telegram, HTTP-запроса, формы или CLI и передавать его в `rtisvg`.

Данные из SQL экранируются шаблонизатором. Дополнительно результирующий SVG проверяется: запрещены скрипты, обработчики событий, `foreignObject`, XML-директивы и внешние ресурсы.

Полная документация API и ограничений находится в [README.md](README.md) и [SECURITY.md](SECURITY.md).
