package rtisvg

import (
	"strings"
)

const (
	tableFontSize   = 15.0
	tableLineHeight = 18.0
)

// measuredCell holds wrapped lines and geometry for one table cell.
type measuredCell struct {
	lines      []string
	lineYs     []float64
	lineHeight float64
	textX      float64
	firstLineY float64
	centerY    float64
	anchor     string
	align      Align
}

// measuredRow is the full layout for one data row (measure → place).
type measuredRow struct {
	height float64
	y      float64
	cells  []measuredCell
}

func measureRows(query queryResult, columns []ColumnData, layout Layout) []measuredRow {
	if len(query.rows) == 0 {
		return nil
	}
	minRowH := layout.RowHeight
	if minRowH <= 0 {
		minRowH = defaultRowHeight
	}
	vPad := layout.CellPadding
	if vPad <= 0 {
		vPad = defaultCellPadding
	}

	rows := make([]measuredRow, len(query.rows))
	y := layout.Top + layout.HeaderHeight
	for rowIndex, values := range query.rows {
		cells := make([]measuredCell, len(columns))
		maxLines := 1
		for colIndex, col := range columns {
			text := cellText(values[colIndex])
			innerW := col.Width - 2*layout.CellPadding
			if innerW < 8 {
				innerW = 8
			}
			lines := wrapText(text, innerW, tableFontSize)
			if len(lines) == 0 {
				lines = []string{""}
			}
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
			cells[colIndex] = measuredCell{
				lines:      lines,
				lineHeight: tableLineHeight,
				textX:      textX(col, layout.CellPadding),
				anchor:     col.Anchor,
				align:      col.Align,
			}
		}
		rowH := float64(maxLines)*tableLineHeight + 2*vPad
		if rowH < minRowH {
			rowH = minRowH
		}
		textTop := y + vPad
		for i := range cells {
			lineYs := make([]float64, len(cells[i].lines))
			for j := range cells[i].lines {
				lineYs[j] = textTop + tableLineHeight*0.82 + float64(j)*tableLineHeight
			}
			cells[i].lineYs = lineYs
			cells[i].firstLineY = lineYs[0]
			cells[i].centerY = y + rowH/2
		}
		rows[rowIndex] = measuredRow{height: rowH, y: y, cells: cells}
		y += rowH
	}
	return rows
}

func cellText(value any) string {
	s, err := formatValue(value)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(s)
}

func runeWidth(r rune, fontSize float64) float64 {
	scale := fontSize / tableFontSize
	switch {
	case r >= 0x0400 && r <= 0x04FF:
		return 8.5 * scale
	case r >= '0' && r <= '9':
		return 8.0 * scale
	case r == ' ':
		return 4.0 * scale
	default:
		return 7.5 * scale
	}
}

func textWidth(s string, fontSize float64) float64 {
	var w float64
	for _, r := range s {
		w += runeWidth(r, fontSize)
	}
	return w
}

func wrapText(text string, maxWidth, fontSize float64) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var lines []string
	for _, para := range strings.Split(text, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, wrapParagraph(para, maxWidth, fontSize)...)
	}
	return lines
}

func wrapParagraph(text string, maxWidth, fontSize float64) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{text}
	}
	var lines []string
	var cur strings.Builder
	curW := 0.0
	spaceW := runeWidth(' ', fontSize)

	flush := func() {
		if cur.Len() == 0 {
			return
		}
		lines = append(lines, cur.String())
		cur.Reset()
		curW = 0
	}

	for _, word := range words {
		ww := textWidth(word, fontSize)
		if cur.Len() > 0 && curW+spaceW+ww > maxWidth {
			flush()
		}
		if ww > maxWidth {
			flush()
			var chunk strings.Builder
			chunkW := 0.0
			for _, r := range word {
				rw := runeWidth(r, fontSize)
				if chunk.Len() > 0 && chunkW+rw > maxWidth {
					lines = append(lines, chunk.String())
					chunk.Reset()
					chunkW = 0
				}
				chunk.WriteRune(r)
				chunkW += rw
			}
			if chunk.Len() > 0 {
				cur.WriteString(chunk.String())
				curW = chunkW
			}
			continue
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
			curW += spaceW
		}
		cur.WriteString(word)
		curW += ww
	}
	flush()
	return lines
}

func columnIndex(names []string, want string) int {
	for i, n := range names {
		if n == want {
			return i
		}
	}
	return -1
}
