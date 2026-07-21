# Report Table Image (SVG)

[![Go Reference](https://pkg.go.dev/badge/github.com/x07-it/rtisvg.svg)](https://pkg.go.dev/github.com/x07-it/rtisvg)
[![CI](https://github.com/x07-it/rtisvg/actions/workflows/ci.yml/badge.svg)](https://github.com/x07-it/rtisvg/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`rtisvg` is a small Go library that converts rows returned by an SQL query into a reusable SVG report and a Telegram-friendly PNG image.

It is designed for SQLite applications, accepts an already-open `*sql.DB`, supports a dynamic number of query columns, and does not require Chromium, ImageMagick, CGO, or an external renderer.

**Made with ❤️ by [Xenon007](https://github.com/Xenon007) for [X07.IT](https://x07.it).**

- Repository: <https://github.com/x07-it/rtisvg>
- Organization: <https://github.com/x07-it>
- Website: <https://x07.it>
- Russian documentation: [README.ru.md](README.ru.md)
- First release checklist: [PUBLISHING.md](PUBLISHING.md)

## Install

```bash
go get github.com/x07-it/rtisvg@latest
```

The application chooses and imports its own SQLite driver. `rtisvg` only receives an open `*sql.DB`.

## Quick start

```go
package report

import (
    "bytes"
    "context"
    "database/sql"
    "embed"

    "github.com/x07-it/rtisvg"
)

//go:embed templates/*.svg
var templates embed.FS

func Build(ctx context.Context, db *sql.DB, category string) (*bytes.Reader, error) {
    result, err := rtisvg.Render(ctx, db, rtisvg.Request{
        Query: `
            SELECT position, participant, score, category, event_date
            FROM daily_report
            WHERE category = ?
            ORDER BY position
        `,
        Args: []any{category},
        Headers: []string{
            "№", "Participant", "Score", "Category", "Date",
        },
        Template: rtisvg.Template{
            FS:   templates,
            Path: "templates/report.svg",
        },
        Data: map[string]any{
            "Title": "Daily results",
        },
        PNG: rtisvg.PNGOptions{
            Scale:      2,
            Background: "#ffffff",
        },
    })
    if err != nil {
        return nil, err
    }

    return bytes.NewReader(result.PNG), nil
}
```

`result.SVG` contains the completed vector document. `result.PNG` contains the raster image. The result also reports row count, column count, logical SVG dimensions, PNG dimensions, and SQL column names.

## Query columns

The number of columns is discovered at runtime through `database/sql.Rows.Columns`. Three, five, or more columns require no API changes.

### Use SQL column names as headers

```go
rtisvg.Request{
    Query: `SELECT * FROM daily_report ORDER BY event_date`,
}
```

### Replace headers positionally

```go
Headers: []string{"№", "Name", "Score", "Date"},
```

### Configure columns

```go
Columns: []rtisvg.Column{
    {Name: "position", Header: "№", Align: rtisvg.AlignCenter, Width: 100},
    {Name: "participant", Header: "Participant"},
    {Name: "score", Header: "Score", Align: rtisvg.AlignRight},
    {Name: "event_date", Header: "Date", Align: rtisvg.AlignCenter},
},
```

`Headers` and `Columns` are mutually exclusive. A zero column width receives an equal share of the remaining table width. If every column has an explicit width, the proportions are normalized to fill the table width.

## SVG template

The template is parsed with Go's context-aware `html/template` package. SQL values are exposed as `.Rows[].Cells[].Text` and are escaped when inserted into SVG text or attributes.

```svg
<svg xmlns="http://www.w3.org/2000/svg"
     width="{{.Width}}" height="{{.Height}}"
     viewBox="0 0 {{.Width}} {{.Height}}">

  {{range .Headers}}
  <text x="{{.TextX}}" y="{{.TextY}}" text-anchor="{{.Anchor}}">
    {{.Text}}
  </text>
  {{end}}

  {{range .Rows}}
    {{range .Cells}}
    <text x="{{.TextX}}" y="{{.TextY}}" text-anchor="{{.Anchor}}">
      {{.Text}}
    </text>
    {{end}}
  {{end}}
</svg>
```

The complete example is in [`templates/report.svg`](templates/report.svg).

### Template root data

| Field | Meaning |
|---|---|
| `.Width`, `.Height` | Logical SVG dimensions |
| `.RowCount`, `.ColCount` | Report dimensions |
| `.Headers` | Header cells with geometry |
| `.Columns` | Resolved query-column metadata |
| `.Rows` | Rows and cells with geometry and formatted values |
| `.Data` | Caller-provided metadata such as title or date |
| `.Layout` | Effective layout values |

Available helpers: `add`, `sub`, `mul`, `div`, `mod`, `even`, `odd`, `lower`, `upper`, `trim`, and `default`.

## Template sources

### `embed.FS` or any `fs.FS`

```go
Template: rtisvg.Template{
    FS:   templates,
    Path: "templates/report.svg",
},
```

### Local file

```go
Template: rtisvg.FileTemplate("./templates/report.svg"),
```

## SQL and security boundary

`rtisvg` is not a sandbox for arbitrary SQL.

- The SQL statement must be authored by the application developer.
- End-user values must be passed through `Request.Args` and SQL placeholders.
- Do not accept a raw query from Telegram, HTTP, CLI input, or another untrusted source.
- By default, the query runs on a dedicated `*sql.Conn` with SQLite `PRAGMA query_only = ON`; the previous value is restored afterward.
- Generated SVG is parsed and rejects active elements, event-handler attributes, XML directives, and external references.
- The SVG template itself is trusted application code. Data returned by SQL is treated as untrusted text.

See [SECURITY.md](SECURITY.md) for the complete model.

## PNG renderer

The default renderer is pure Go. It uses `oksvg` and `rasterx` for SVG geometry and a bundled Go font for table text, including common Latin and Cyrillic characters.

The renderer intentionally targets report-style SVG rather than a browser-complete SVG implementation. Supported templates should prefer:

- `svg`, `g`, `rect`, `line`, `circle`, `ellipse`, polygon/path geometry;
- solid fills, strokes, opacity, simple gradients supported by `oksvg`;
- `text` and basic `tspan` with numeric `x` and `y`;
- `translate`, uniform positive `scale`, and equivalent non-skewed matrix transforms for text.

Not supported for text: rotation, skew, browser CSS layout, remote web fonts, `foreignObject`, JavaScript, animation, or external resources.

A different renderer can be injected with `RenderWith` or `NewWithRasterizer` without changing SQL/template code.

## SVG-only rendering

```go
result, err := rtisvg.RenderSVG(ctx, db, request)
```

This executes the query and template but skips PNG generation.

## Limits

Defaults protect the process from accidental oversized reports:

- 10,000 rows;
- 4 MiB template;
- 16 MiB generated SVG;
- 64 MiB generated PNG;
- 32 million raster pixels after scaling.

Override them through `Request.Limits`. A negative `MaxRows` disables the row-count limit.

## License

MIT. See [LICENSE](LICENSE).

Copyright (c) 2026 X07.IT.
