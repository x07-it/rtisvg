package rtisvg

import (
	"context"
	"io/fs"
)

// Align controls horizontal cell alignment.
type Align string

const (
	AlignLeft   Align = "left"
	AlignCenter Align = "center"
	AlignRight  Align = "right"
)

// FormatFunc converts a scanned SQL value into text for the SVG template.
type FormatFunc func(value any) (string, error)

// Column customizes one query column. Columns are positional and must match the
// order returned by the SELECT statement.
type Column struct {
	// Name optionally asserts the expected SQL column name.
	Name string
	// Header is displayed in the table header. An empty value uses the SQL name.
	Header string
	// Align defaults to AlignLeft.
	Align Align
	// Width is the logical SVG width. Zero shares the remaining width equally.
	Width float64
	// Formatter overrides the default SQL value formatter.
	Formatter FormatFunc
}

// Template identifies an SVG Go template in an fs.FS.
type Template struct {
	FS   fs.FS
	Path string
}

// Layout controls generated table geometry in logical SVG pixels.
type Layout struct {
	Width        float64
	PaddingX     float64
	Top          float64
	HeaderHeight float64
	RowHeight    float64
	Bottom       float64
	CellPadding  float64
}

// PNGOptions controls raster output.
type PNGOptions struct {
	// Scale multiplies PNG pixel dimensions. Zero means 1.
	Scale float64
	// Background is an optional SVG/CSS color. Empty means transparent.
	Background string
}

// Limits protects a process from unexpectedly large reports. Zero uses the
// package default. A negative MaxRows disables only the row-count limit.
type Limits struct {
	MaxRows          int
	MaxTemplateBytes int64
	MaxSVGBytes      int
	MaxPNGBytes      int
	// MaxPixels limits Width*Height after PNG scaling.
	MaxPixels int64
}

// Request describes one report render.
type Request struct {
	Query string
	Args  []any

	// Headers is the compact positional form. It is mutually exclusive with Columns.
	Headers []string
	// Columns is the extended positional form. It is mutually exclusive with Headers.
	Columns []Column

	Template Template
	Data     map[string]any
	Layout   Layout
	PNG      PNGOptions
	Limits   Limits

	// DisableQueryOnly skips the SQLite PRAGMA query_only guard. It should be used
	// only for drivers that do not implement that SQLite pragma.
	DisableQueryOnly bool
}

// RasterizeOptions are supplied to a Rasterizer after the SVG has been rendered.
type RasterizeOptions struct {
	Width      int
	Height     int
	Scale      float64
	Background string
}

// Rasterizer converts a completed SVG document to PNG.
type Rasterizer interface {
	Rasterize(ctx context.Context, svg []byte, options RasterizeOptions) ([]byte, error)
}

// Result contains both reusable vector output and Telegram-friendly PNG output.
type Result struct {
	PNG []byte
	SVG []byte

	// Width and Height are logical SVG dimensions.
	Width  int
	Height int
	// PNGWidth and PNGHeight are raster pixel dimensions. They are zero for RenderSVG.
	PNGWidth  int
	PNGHeight int

	Rows        int
	Columns     int
	ColumnNames []string
}

// TemplateData is the root object available inside an SVG Go template.
type TemplateData struct {
	Width  float64
	Height float64

	RowCount int
	ColCount int

	Headers []HeaderData
	Columns []ColumnData
	Rows    []RowData
	Data    map[string]any
	Layout  Layout
}

// ColumnData contains computed geometry for a query column.
type ColumnData struct {
	Index   int
	Name    string
	Header  string
	Align   Align
	Anchor  string
	X       float64
	Width   float64
	CenterX float64
	Right   float64
}

// HeaderData describes one rendered header cell.
type HeaderData struct {
	Index  int
	Name   string
	Text   string
	Align  Align
	Anchor string

	X      float64
	Y      float64
	Width  float64
	Height float64
	TextX  float64
	TextY  float64
}

// RowData describes one query row.
type RowData struct {
	Index   int
	Number  int
	Y       float64
	Height  float64
	CenterY float64
	Cells   []CellData
}

// CellData describes one query value and its computed cell geometry.
type CellData struct {
	RowIndex    int
	ColumnIndex int
	ColumnName  string
	Text        string
	Lines       []string
	LineYs      []float64
	LineHeight  float64
	Raw         any
	Align       Align
	Anchor      string

	X      float64
	Y      float64
	Width  float64
	Height float64
	TextX  float64
	TextY  float64
	// CenterY vertically centers single-line cells (e.g. row number).
	CenterY float64
}
