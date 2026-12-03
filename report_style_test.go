package rtisvg

import "testing"

func TestMatchResultRowFill(t *testing.T) {
	row := RowData{Cells: []CellData{
		{ColumnName: "label", Text: "Итог матча"},
		{ColumnName: "value", Text: "Победа"},
	}}
	if matchResultRowFill(row) != "#d9ead3" {
		t.Fatalf("victory fill: %q", matchResultRowFill(row))
	}
	row.Cells[1].Text = "Поражение"
	if matchResultRowFill(row) != "#f4cccc" {
		t.Fatalf("defeat fill: %q", matchResultRowFill(row))
	}
	row.Cells[1].Text = "Ничья"
	if matchResultRowFill(row) != "#fff2cc" {
		t.Fatalf("draw fill: %q", matchResultRowFill(row))
	}
	row.Cells[0].Text = "Счёт матча"
	if matchResultRowFill(row) != "#eef1f4" {
		t.Fatalf("normal row fill: %q", matchResultRowFill(row))
	}
}

func TestResultsRowFillCustomColors(t *testing.T) {
	row := RowData{Cells: []CellData{
		{ColumnName: "label", Text: "Итог матча"},
		{ColumnName: "value", Text: "Победа"},
	}}
	data := map[string]any{"color_win": "#112233", "color_row_normal": "#aabbcc"}
	if resultsRowFill(row, data) != "#112233" {
		t.Fatalf("custom win: %q", resultsRowFill(row, data))
	}
	row.Cells[0].Text = "Счёт"
	if resultsRowFill(row, data) != "#aabbcc" {
		t.Fatalf("custom row: %q", resultsRowFill(row, data))
	}
	row.Cells[0].Text = "Дом/выезд"
	data["color_row_secondary"] = "#ddeeff"
	if resultsRowFill(row, data) != "#ddeeff" {
		t.Fatalf("secondary block: %q", resultsRowFill(row, data))
	}
}

func TestMeasureRowsNoExtraGapBeforeHomeAway(t *testing.T) {
	query := queryResult{
		columnNames: []string{"label", "value"},
		rows: [][]any{
			{"Изменение позиции", "3 место"},
			{"Дом/выезд", "Выездная"},
		},
	}
	layout := Layout{Top: 0, HeaderHeight: 40, RowHeight: 40, CellPadding: 8}
	cols := []ColumnData{
		{Name: "label", Width: 200, Align: AlignLeft, Anchor: "start", X: 0},
		{Name: "value", Width: 200, Align: AlignCenter, Anchor: "middle", X: 200, CenterX: 300},
	}
	measured := measureRows(query, cols, layout)
	gap := measured[1].y - (measured[0].y + measured[0].height)
	if gap > 0.01 {
		t.Fatalf("unexpected gap before Дом/выезд: %.2f", gap)
	}
}
