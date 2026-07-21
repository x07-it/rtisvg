//go:build ignore

package main

import (
	"bytes"
	"context"
	"database/sql"
	"embed"
	"log"

	"github.com/x07-it/rtisvg"
)

//go:embed report.svg
var templates embed.FS

func buildTelegramImage(ctx context.Context, db *sql.DB) *bytes.Reader {
	result, err := rtisvg.Render(ctx, db, rtisvg.Request{
		Query: `
			SELECT position, participant, score, category, event_date
			FROM daily_report
			WHERE category = ?
			ORDER BY position
		`,
		Args: []any{"junior"},
		Headers: []string{
			"№",
			"Участник",
			"Баллы",
			"Категория",
			"Дата",
		},
		Template: rtisvg.Template{
			FS:   templates,
			Path: "report.svg",
		},
		Data: map[string]any{
			"Title":    "Результаты соревнований",
			"Subtitle": "Категория: junior",
		},
		PNG: rtisvg.PNGOptions{
			Scale:      2,
			Background: "#ffffff",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Pass this reader to the photo-upload method of your Telegram library.
	return bytes.NewReader(result.PNG)
}

func main() {}
