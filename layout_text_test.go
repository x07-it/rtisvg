package rtisvg

import (
	"testing"
)

func TestWrapTextLongRussianLabels(t *testing.T) {
	const innerW = 182.0 // field column inner width at font 15
	cases := []struct {
		label string
		value string
	}{
		{label: "Игр регулярного чемпионата сыграно", value: "5"},
		{label: "Всего игр в регулярном чемпионате", value: "6"},
	}
	for _, tc := range cases {
		labelLines := wrapText(tc.label, innerW, tableFontSize)
		if len(labelLines) < 2 {
			t.Fatalf("label %q: expected wrap into multiple lines, got %v", tc.label, labelLines)
		}
		valueLines := wrapText(tc.value, 450, tableFontSize)
		if len(valueLines) != 1 {
			t.Fatalf("value %q: expected single line, got %v", tc.value, valueLines)
		}
	}
}

func TestWrapTextLongValue(t *testing.T) {
	val := "Локомотив-м (Пенза) — очень длинное название соперника для проверки переноса"
	lines := wrapText(val, 120, tableFontSize)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped value, got %v", lines)
	}
}

func TestMeasureRowsIncreasesHeightForWrappedLabel(t *testing.T) {
	layout := Layout{
		Width: 768, PaddingX: 32, Top: 72, HeaderHeight: 44, RowHeight: 40, Bottom: 32, CellPadding: 14,
	}
	columns := []ColumnData{
		{Index: 0, Name: "row_no", Header: "№", Align: AlignCenter, Anchor: "middle", X: 32, Width: 44, CenterX: 54, Right: 76},
		{Index: 1, Name: "label", Header: "Поле", Align: AlignLeft, Anchor: "start", X: 76, Width: 210, CenterX: 181, Right: 286},
		{Index: 2, Name: "value", Header: "Значение", Align: AlignLeft, Anchor: "start", X: 286, Width: 450, CenterX: 511, Right: 736},
	}
	query := queryResult{
		columnNames: []string{"row_no", "label", "value"},
		rows: [][]any{
			{"16", "Игр регулярного чемпионата сыграно", "5"},
			{"17", "Всего игр в регулярном чемпионате", "6"},
		},
	}
	measured := measureRows(query, columns, layout)
	if len(measured) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(measured))
	}
	if measured[0].height <= layout.RowHeight {
		t.Fatalf("row 16: expected height > %v, got %v", layout.RowHeight, measured[0].height)
	}
	if measured[1].y != measured[0].y+measured[0].height {
		t.Fatalf("row 17 should start after row 16: y=%v want %v", measured[1].y, measured[0].y+measured[0].height)
	}
	if len(measured[0].cells[1].lines) < 2 {
		t.Fatalf("label should wrap: %v", measured[0].cells[1].lines)
	}
}

func TestWrapTextExplicitNewline(t *testing.T) {
	lines := wrapText("строка 1\nочень длинная строка 2 с продолжением для переноса по ширине", 80, tableFontSize)
	if len(lines) < 2 {
		t.Fatalf("expected wrapped lines after explicit newline, got %v", lines)
	}
}

func TestMeasureRowsCellLinesStayInsideRow(t *testing.T) {
	layout := Layout{
		Width: 768, PaddingX: 32, Top: 72, HeaderHeight: 44, RowHeight: 40, Bottom: 32, CellPadding: 14,
	}
	columns := []ColumnData{
		{Index: 0, Name: "no", Width: 44, X: 32, Align: AlignCenter, Anchor: "middle"},
		{Index: 1, Name: "title", Width: 200, X: 76, Align: AlignLeft, Anchor: "start"},
		{Index: 2, Name: "sport", Width: 200, X: 276, Align: AlignLeft, Anchor: "start"},
	}
	longTitle := "Кубок России по спорту глухих, велосипедный спорт - маунтинбайк"
	query := queryResult{
		columnNames: []string{"no", "title", "sport"},
		rows:        [][]any{{"1", longTitle, "Спорт глухих, велоспорт"}},
	}
	measured := measureRows(query, columns, layout)
	row := measured[0]
	rowBottom := row.y + row.height
	for _, cell := range row.cells {
		if len(cell.lineYs) == 0 {
			continue
		}
		lastY := cell.lineYs[len(cell.lineYs)-1]
		if lastY > rowBottom {
			t.Fatalf("line baseline %.2f below row bottom %.2f", lastY, rowBottom)
		}
	}
	if row.height < float64(len(row.cells[1].lines))*tableLineHeight+2*layout.CellPadding {
		t.Fatalf("row height too small for wrapped title: h=%v lines=%d", row.height, len(row.cells[1].lines))
	}
}
