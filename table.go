package rtisvg

import (
	"fmt"
	"math"
)

func buildTemplateData(query queryResult, req Request, layout Layout) (TemplateData, error) {
	columns, err := resolveColumns(query.columnNames, req.Headers, req.Columns, layout)
	if err != nil {
		return TemplateData{}, err
	}

	measured := measureRows(query, columns, layout)
	totalRowH := 0.0
	for _, row := range measured {
		totalRowH += row.height
	}
	height := layout.Top + layout.HeaderHeight + totalRowH + layout.Bottom
	data := TemplateData{
		Width:    layout.Width,
		Height:   height,
		RowCount: len(query.rows),
		ColCount: len(columns),
		Columns:  columns,
		Data:     req.Data,
		Layout:   layout,
	}
	if data.Data == nil {
		data.Data = map[string]any{}
	}

	data.Headers = make([]HeaderData, len(columns))
	for i, col := range columns {
		data.Headers[i] = HeaderData{
			Index:  i,
			Name:   col.Name,
			Text:   col.Header,
			Align:  col.Align,
			Anchor: col.Anchor,
			X:      col.X,
			Y:      layout.Top,
			Width:  col.Width,
			Height: layout.HeaderHeight,
			TextX:  textX(col, layout.CellPadding),
			TextY:  layout.Top + layout.HeaderHeight*0.66,
		}
	}

	data.Rows = make([]RowData, len(query.rows))
	for rowIndex, values := range query.rows {
		mrow := measured[rowIndex]
		row := RowData{
			Index:   rowIndex,
			Number:  rowIndex + 1,
			Y:       mrow.y,
			Height:  mrow.height,
			CenterY: mrow.y + mrow.height/2,
			Cells:   make([]CellData, len(columns)),
		}

		for colIndex, col := range columns {
			value := values[colIndex]
			formatter := reqColumnFormatter(req.Columns, colIndex)
			var text string
			var err error
			if formatter != nil {
				text, err = formatter(value)
			} else {
				text, err = formatValue(value)
			}
			if err != nil {
				return TemplateData{}, fmt.Errorf("rtisvg: format row %d column %q: %w", rowIndex+1, col.Name, err)
			}
			mc := mrow.cells[colIndex]
			row.Cells[colIndex] = CellData{
				RowIndex:    rowIndex,
				ColumnIndex: colIndex,
				ColumnName:  col.Name,
				Text:        text,
				Lines:       mc.lines,
				LineYs:      mc.lineYs,
				LineHeight:  mc.lineHeight,
				Raw:         value,
				Align:       col.Align,
				Anchor:      col.Anchor,
				X:           col.X,
				Y:           mrow.y,
				Width:       col.Width,
				Height:      mrow.height,
				TextX:       mc.textX,
				TextY:       mc.firstLineY,
				CenterY:     mc.centerY,
			}
		}
		data.Rows[rowIndex] = row
	}
	return data, nil
}

func resolveColumns(names, headers []string, specs []Column, layout Layout) ([]ColumnData, error) {
	if len(headers) > 0 && len(specs) > 0 {
		return nil, fmt.Errorf("%w: Headers and Columns are mutually exclusive", ErrInvalidColumns)
	}
	if len(headers) > 0 && len(headers) != len(names) {
		return nil, fmt.Errorf("%w: got %d headers for %d query columns", ErrInvalidColumns, len(headers), len(names))
	}
	if len(specs) > 0 && len(specs) != len(names) {
		return nil, fmt.Errorf("%w: got %d column definitions for %d query columns", ErrInvalidColumns, len(specs), len(names))
	}

	tableWidth := layout.Width - 2*layout.PaddingX
	if tableWidth <= 0 {
		return nil, fmt.Errorf("%w: layout width must exceed horizontal padding", ErrInvalidColumns)
	}

	widths := make([]float64, len(names))
	fixed, flexible := 0.0, 0
	for i := range names {
		if len(specs) > 0 {
			if specs[i].Name != "" && specs[i].Name != names[i] {
				return nil, fmt.Errorf("%w: column %d expected %q, query returned %q", ErrInvalidColumns, i, specs[i].Name, names[i])
			}
			if specs[i].Width < 0 || math.IsNaN(specs[i].Width) || math.IsInf(specs[i].Width, 0) {
				return nil, fmt.Errorf("%w: invalid width for column %q", ErrInvalidColumns, names[i])
			}
			widths[i] = specs[i].Width
		}
		if widths[i] == 0 {
			flexible++
		} else {
			fixed += widths[i]
		}
	}
	if fixed > tableWidth {
		return nil, fmt.Errorf("%w: fixed column widths %.2f exceed table width %.2f", ErrInvalidColumns, fixed, tableWidth)
	}
	if flexible > 0 {
		remaining := (tableWidth - fixed) / float64(flexible)
		if remaining <= 0 {
			return nil, fmt.Errorf("%w: no width remains for flexible columns", ErrInvalidColumns)
		}
		for i := range widths {
			if widths[i] == 0 {
				widths[i] = remaining
			}
		}
	} else if math.Abs(fixed-tableWidth) > 0.01 {
		// Explicit widths are normalized to fill the table without changing proportions.
		ratio := tableWidth / fixed
		for i := range widths {
			widths[i] *= ratio
		}
	}

	out := make([]ColumnData, len(names))
	x := layout.PaddingX
	for i, name := range names {
		header := name
		align := AlignLeft
		if len(headers) > 0 {
			header = headers[i]
		}
		if len(specs) > 0 {
			if specs[i].Header != "" {
				header = specs[i].Header
			}
			align = specs[i].Align
		}
		if align == "" {
			align = AlignLeft
		}
		if !validAlign(align) {
			return nil, fmt.Errorf("%w: invalid alignment %q for column %q", ErrInvalidColumns, align, name)
		}
		out[i] = ColumnData{
			Index:   i,
			Name:    name,
			Header:  header,
			Align:   align,
			Anchor:  textAnchor(align),
			X:       x,
			Width:   widths[i],
			CenterX: x + widths[i]/2,
			Right:   x + widths[i],
		}
		x += widths[i]
	}
	return out, nil
}

func reqColumnFormatter(columns []Column, index int) FormatFunc {
	if len(columns) == 0 {
		return nil
	}
	return columns[index].Formatter
}

func validAlign(align Align) bool {
	return align == AlignLeft || align == AlignCenter || align == AlignRight
}

func textAnchor(align Align) string {
	switch align {
	case AlignCenter:
		return "middle"
	case AlignRight:
		return "end"
	default:
		return "start"
	}
}

func textX(column ColumnData, padding float64) float64 {
	switch column.Align {
	case AlignCenter:
		return column.CenterX
	case AlignRight:
		return column.Right - padding
	default:
		return column.X + padding
	}
}
