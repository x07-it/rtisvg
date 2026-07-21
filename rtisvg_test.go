package rtisvg

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
)

type fakeState struct {
	mu                sync.Mutex
	columns           []string
	rows              [][]driver.Value
	queryOnly         bool
	queryOnlyAtSelect bool
	query             string
	args              []driver.NamedValue
}

type fakeDriver struct{ state *fakeState }

type fakeConn struct{ state *fakeState }

type fakeRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

type fakeResult int64

func (d fakeDriver) Open(string) (driver.Conn, error) { return &fakeConn{state: d.state}, nil }
func (c *fakeConn) Close() error                      { return nil }
func (c *fakeConn) Begin() (driver.Tx, error)         { return nil, errors.New("transactions unsupported") }
func (c *fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare unsupported")
}

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	normalized := strings.ToUpper(strings.TrimSpace(query))
	if normalized == "PRAGMA QUERY_ONLY" {
		value := int64(0)
		if c.state.queryOnly {
			value = 1
		}
		return &fakeRows{columns: []string{"query_only"}, rows: [][]driver.Value{{value}}}, nil
	}
	if strings.HasPrefix(normalized, "SELECT") || strings.HasPrefix(normalized, "WITH") {
		c.state.query = query
		c.state.args = append([]driver.NamedValue(nil), args...)
		c.state.queryOnlyAtSelect = c.state.queryOnly
		rows := make([][]driver.Value, len(c.state.rows))
		for i := range c.state.rows {
			rows[i] = append([]driver.Value(nil), c.state.rows[i]...)
		}
		return &fakeRows{columns: append([]string(nil), c.state.columns...), rows: rows}, nil
	}
	return nil, fmt.Errorf("unsupported query %q", query)
}

func (c *fakeConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	normalized := strings.ToUpper(strings.TrimSpace(query))
	switch normalized {
	case "PRAGMA QUERY_ONLY = ON":
		c.state.queryOnly = true
	case "PRAGMA QUERY_ONLY = OFF":
		c.state.queryOnly = false
	default:
		return nil, fmt.Errorf("unsupported exec %q", query)
	}
	return fakeResult(0), nil
}

func (r *fakeRows) Columns() []string { return r.columns }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.index >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.index])
	r.index++
	return nil
}

func (r fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (r fakeResult) RowsAffected() (int64, error) { return int64(r), nil }

var fakeDriverCounter atomic.Uint64

func openFakeDB(t *testing.T, columns []string, rows [][]driver.Value) (*sql.DB, *fakeState) {
	t.Helper()
	state := &fakeState{columns: columns, rows: rows}
	name := fmt.Sprintf("rtisvg-test-%d", fakeDriverCounter.Add(1))
	sql.Register(name, fakeDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, state
}

type recordingRasterizer struct {
	document []byte
	options  RasterizeOptions
}

func (r *recordingRasterizer) Rasterize(_ context.Context, document []byte, options RasterizeOptions) ([]byte, error) {
	r.document = append([]byte(nil), document...)
	r.options = options
	return []byte("\x89PNG\r\n\x1a\nFAKE"), nil
}

func templateFS(t *testing.T, document string) fs.FS {
	t.Helper()
	return fstest.MapFS{
		"report.svg": &fstest.MapFile{Data: []byte(document), Mode: 0o444},
	}
}

func TestRenderWithDynamicColumnsAndQueryOnly(t *testing.T) {
	db, state := openFakeDB(t,
		[]string{"position", "name", "score", "category"},
		[][]driver.Value{
			{int64(1), "Alice & Bob", float64(98.5), "A"},
			{int64(2), "<script>alert(1)</script>", float64(91), "B"},
		},
	)
	rasterizer := &recordingRasterizer{}

	result, err := RenderWith(context.Background(), db, Request{
		Query:   "SELECT position, name, score, category FROM report WHERE category = ?",
		Args:    []any{"all"},
		Headers: []string{"№", "Участник", "Баллы", "Категория"},
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}" viewBox="0 0 {{.Width}} {{.Height}}">
<rect width="{{.Width}}" height="{{.Height}}" fill="#fff"/>
{{range .Headers}}<text x="{{.TextX}}" y="{{.TextY}}" text-anchor="{{.Anchor}}">{{.Text}}</text>{{end}}
{{range .Rows}}{{range .Cells}}<text x="{{.TextX}}" y="{{.TextY}}" text-anchor="{{.Anchor}}">{{.Text}}</text>{{end}}{{end}}
</svg>`), Path: "report.svg"},
		PNG: PNGOptions{Scale: 2, Background: "#ffffff"},
	}, rasterizer)
	if err != nil {
		t.Fatalf("RenderWith() error = %v", err)
	}

	if result.Rows != 2 || result.Columns != 4 {
		t.Fatalf("unexpected dimensions: rows=%d columns=%d", result.Rows, result.Columns)
	}
	if result.Width != 1200 || result.PNGWidth != 2400 {
		t.Fatalf("unexpected widths: SVG=%d PNG=%d", result.Width, result.PNGWidth)
	}
	if got := string(result.PNG[:8]); got != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("unexpected PNG signature %q", got)
	}
	if strings.Contains(string(result.SVG), "<script>alert") {
		t.Fatal("SQL value was injected as an SVG element")
	}
	if !strings.Contains(string(result.SVG), "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Fatalf("SQL value was not escaped: %s", result.SVG)
	}
	if rasterizer.options.Scale != 2 || rasterizer.options.Width != result.Width {
		t.Fatalf("unexpected raster options: %+v", rasterizer.options)
	}

	state.mu.Lock()
	defer state.mu.Unlock()
	if !state.queryOnlyAtSelect {
		t.Fatal("SELECT did not execute with PRAGMA query_only enabled")
	}
	if state.queryOnly {
		t.Fatal("PRAGMA query_only was not restored")
	}
	if len(state.args) != 1 || state.args[0].Value != "all" {
		t.Fatalf("query arguments were not forwarded: %#v", state.args)
	}
}

func TestRenderSVGUsesQueryColumnNames(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id", "title", "created_at"}, [][]driver.Value{{int64(1), "Example", "2026-07-21"}})
	result, err := RenderSVG(context.Background(), db, Request{
		Query: "SELECT * FROM report_view ORDER BY created_at",
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}">
{{range .Headers}}<text x="{{.TextX}}" y="{{.TextY}}">{{.Text}}</text>{{end}}
</svg>`), Path: "report.svg"},
	})
	if err != nil {
		t.Fatalf("RenderSVG() error = %v", err)
	}
	for _, name := range []string{"id", "title", "created_at"} {
		if !strings.Contains(string(result.SVG), ">"+name+"</text>") {
			t.Fatalf("missing derived header %q in %s", name, result.SVG)
		}
	}
	if result.PNG != nil || result.PNGWidth != 0 {
		t.Fatal("RenderSVG unexpectedly created PNG data")
	}
}

func TestColumnsValidation(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id", "title"}, nil)
	_, err := RenderSVG(context.Background(), db, Request{
		Query:    "SELECT id, title FROM report",
		Headers:  []string{"ID"},
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}"></svg>`), Path: "report.svg"},
	})
	if !errors.Is(err, ErrInvalidColumns) {
		t.Fatalf("expected ErrInvalidColumns, got %v", err)
	}
}

func TestUnsafeSVGIsRejected(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id"}, [][]driver.Value{{int64(1)}})
	_, err := RenderSVG(context.Background(), db, Request{
		Query:    "SELECT id FROM report",
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}"><script>alert(1)</script></svg>`), Path: "report.svg"},
	})
	if !errors.Is(err, ErrUnsafeSVG) {
		t.Fatalf("expected ErrUnsafeSVG, got %v", err)
	}
}

func TestExtendedColumns(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id", "score"}, [][]driver.Value{{int64(7), float64(95.25)}})
	result, err := RenderSVG(context.Background(), db, Request{
		Query: "SELECT id, score FROM report",
		Columns: []Column{
			{Name: "id", Header: "№", Align: AlignCenter, Width: 200},
			{Name: "score", Header: "Score", Align: AlignRight, Formatter: func(value any) (string, error) {
				return fmt.Sprintf("%.1f pt", value), nil
			}},
		},
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}">
{{range .Rows}}{{range .Cells}}<text x="{{.TextX}}" y="{{.TextY}}" text-anchor="{{.Anchor}}">{{.Text}}</text>{{end}}{{end}}
</svg>`), Path: "report.svg"},
	})
	if err != nil {
		t.Fatalf("RenderSVG() error = %v", err)
	}
	if !strings.Contains(string(result.SVG), `text-anchor="middle">7</text>`) {
		t.Fatalf("center alignment not rendered: %s", result.SVG)
	}
	if !strings.Contains(string(result.SVG), `text-anchor="end">95.2 pt</text>`) {
		t.Fatalf("formatter/right alignment not rendered: %s", result.SVG)
	}
}

func TestFileTemplate(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/report.svg"
	document := `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}"><text x="10" y="20">{{.RowCount}}</text></svg>`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	db, _ := openFakeDB(t, []string{"id"}, [][]driver.Value{{int64(1)}})
	result, err := RenderSVG(context.Background(), db, Request{
		Query:    "SELECT id FROM report",
		Template: FileTemplate(path),
	})
	if err != nil {
		t.Fatalf("RenderSVG() error = %v", err)
	}
	if !strings.Contains(string(result.SVG), ">1</text>") {
		t.Fatalf("unexpected SVG: %s", result.SVG)
	}
}

func TestExternalSVGReferenceIsRejected(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id"}, [][]driver.Value{{int64(1)}})
	_, err := RenderSVG(context.Background(), db, Request{
		Query:    "SELECT id FROM report",
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"><rect width="100" height="100" fill="url(https://example.invalid/a.svg#paint)"/></svg>`), Path: "report.svg"},
	})
	if !errors.Is(err, ErrUnsafeSVG) {
		t.Fatalf("expected ErrUnsafeSVG, got %v", err)
	}
}

func TestPixelLimit(t *testing.T) {
	db, _ := openFakeDB(t, []string{"id"}, [][]driver.Value{{int64(1)}})
	_, err := RenderWith(context.Background(), db, Request{
		Query:    "SELECT id FROM report",
		Template: Template{FS: templateFS(t, `<svg xmlns="http://www.w3.org/2000/svg" width="{{.Width}}" height="{{.Height}}"></svg>`), Path: "report.svg"},
		PNG:      PNGOptions{Scale: 10},
		Limits:   Limits{MaxPixels: 100},
	}, &recordingRasterizer{})
	if !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded, got %v", err)
	}
}
