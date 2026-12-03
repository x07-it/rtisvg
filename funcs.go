package rtisvg

import (
	"fmt"
	"html/template"
	"math"
	"strings"
)

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"add": func(a, b float64) float64 { return a + b },
		"sub": func(a, b float64) float64 { return a - b },
		"mul": func(a, b float64) float64 { return a * b },
		"div": safeDiv,
		"mod": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a % b
		},
		"even":    func(v int) bool { return v%2 == 0 },
		"odd":     func(v int) bool { return v%2 != 0 },
		"lower":   strings.ToLower,
		"upper":   strings.ToUpper,
		"trim":    strings.TrimSpace,
		"default": defaultValue,
		"rowCellText":          rowCellText,
		"matchResultRowFill":   matchResultRowFill,
		"dataColor":            dataColor,
		"resultsRowFill":       resultsRowFill,
		"isResultsSecondary":   isResultsSecondaryRow,
		"rowBodyFontSize":      rowBodyFontSize,
	}
}

func rowCellText(row RowData, columnName string) string {
	for _, c := range row.Cells {
		if c.ColumnName == columnName {
			return strings.TrimSpace(c.Text)
		}
	}
	return ""
}

// matchResultRowFill returns a row background for «Итог матча» or empty for default striping.
func matchResultRowFill(row RowData) string {
	return resultsRowFill(row, nil)
}

func dataColor(data map[string]any, key, fallback string) string {
	if data == nil {
		return fallback
	}
	v, ok := data[key]
	if !ok || v == nil {
		return fallback
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "" {
		return fallback
	}
	return s
}

// resultsRowFill returns row background using optional $.Data color_* keys.
func resultsRowFill(row RowData, data map[string]any) string {
	if rowCellText(row, "label") == "Итог матча" {
		switch rowCellText(row, "value") {
		case "Победа":
			return dataColor(data, "color_win", "#d9ead3")
		case "Поражение":
			return dataColor(data, "color_loss", "#f4cccc")
		case "Ничья":
			return dataColor(data, "color_draw", "#fff2cc")
		}
	}
	if isResultsSecondaryRow(row) {
		return dataColor(data, "color_row_secondary", "#ffffff")
	}
	return dataColor(data, "color_row_normal", "#eef1f4")
}

func isResultsSecondaryRow(row RowData) bool {
	switch rowCellText(row, "label") {
	case "Дом/выезд", "Факт", "Дата след. матча", "Следующая игра", "Следующий соперник",
		"Игр регулярного чемпионата сыграно", "Всего игр в регулярном чемпионате":
		return true
	default:
		return false
	}
}

func rowBodyFontSize(row RowData) float64 {
	if isResultsSecondaryRow(row) {
		return 13
	}
	return tableFontSize
}

func safeDiv(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("rtisvg: template division by zero")
	}
	return a / b, nil
}

func defaultValue(fallback, value any) any {
	if value == nil {
		return fallback
	}
	switch v := value.(type) {
	case string:
		if v == "" {
			return fallback
		}
	case float64:
		if v == 0 || math.IsNaN(v) {
			return fallback
		}
	}
	return value
}
