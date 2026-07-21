package rtisvg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"math"
	"strings"

	"github.com/x07-it/rtisvg/internal/svgpng"
)

// Renderer renders reports with a configurable PNG rasterizer.
type Renderer struct {
	rasterizer Rasterizer
}

// New creates a renderer using the package's pure-Go PNG implementation.
func New() *Renderer {
	return &Renderer{rasterizer: defaultRasterizer{}}
}

// NewWithRasterizer creates a renderer with a caller-supplied rasterizer.
func NewWithRasterizer(rasterizer Rasterizer) *Renderer {
	return &Renderer{rasterizer: rasterizer}
}

// Render creates SVG and PNG output using the default pure-Go rasterizer.
func Render(ctx context.Context, db *sql.DB, req Request) (Result, error) {
	return New().Render(ctx, db, req)
}

// RenderWith creates SVG and PNG output using a caller-supplied rasterizer.
func RenderWith(ctx context.Context, db *sql.DB, req Request, rasterizer Rasterizer) (Result, error) {
	return NewWithRasterizer(rasterizer).Render(ctx, db, req)
}

// RenderSVG executes the query and template but skips PNG rasterization.
func RenderSVG(ctx context.Context, db *sql.DB, req Request) (Result, error) {
	return render(ctx, db, req, nil, false)
}

// Render creates SVG and PNG output.
func (r *Renderer) Render(ctx context.Context, db *sql.DB, req Request) (Result, error) {
	if r == nil || r.rasterizer == nil {
		return Result{}, ErrNilRasterizer
	}
	return render(ctx, db, req, r.rasterizer, true)
}

func render(ctx context.Context, db *sql.DB, req Request, rasterizer Rasterizer, makePNG bool) (Result, error) {
	if db == nil {
		return Result{}, ErrNilDatabase
	}
	if strings.TrimSpace(req.Query) == "" {
		return Result{}, ErrEmptyQuery
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	limits := normalizeLimits(req.Limits)
	layout := normalizeLayout(req.Layout)
	if err := validateLayout(layout); err != nil {
		return Result{}, err
	}
	pngOptions := normalizePNG(req.PNG)

	source, err := readTemplate(req.Template, limits.MaxTemplateBytes)
	if err != nil {
		return Result{}, err
	}

	query, err := runQuery(ctx, db, req, limits)
	if err != nil {
		return Result{}, err
	}
	data, err := buildTemplateData(query, req, layout)
	if err != nil {
		return Result{}, err
	}

	tpl, err := template.New(req.Template.Path).
		Funcs(templateFuncs()).
		Option("missingkey=error").
		Parse(string(source))
	if err != nil {
		return Result{}, fmt.Errorf("%w: parse %q: %v", ErrInvalidTemplate, req.Template.Path, err)
	}

	output := &limitedBuffer{max: limits.MaxSVGBytes}
	if err := tpl.Execute(output, data); err != nil {
		return Result{}, fmt.Errorf("rtisvg: execute SVG template: %w", err)
	}
	svg := append([]byte(nil), output.Bytes()...)
	if err := validateSVG(svg); err != nil {
		return Result{}, err
	}

	width := int(math.Ceil(data.Width))
	height := int(math.Ceil(data.Height))
	result := Result{
		SVG:         svg,
		Width:       width,
		Height:      height,
		Rows:        data.RowCount,
		Columns:     data.ColCount,
		ColumnNames: append([]string(nil), query.columnNames...),
	}
	if !makePNG {
		return result, nil
	}
	if rasterizer == nil {
		return Result{}, ErrNilRasterizer
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	result.PNGWidth = int(math.Ceil(float64(width) * pngOptions.Scale))
	result.PNGHeight = int(math.Ceil(float64(height) * pngOptions.Scale))
	tooManyPixels := result.PNGWidth <= 0 || result.PNGHeight <= 0 || int64(result.PNGWidth) > limits.MaxPixels/int64(result.PNGHeight)
	if tooManyPixels {
		return Result{}, fmt.Errorf("%w: PNG dimensions %dx%d exceed the %d-pixel limit", ErrLimitExceeded, result.PNGWidth, result.PNGHeight, limits.MaxPixels)
	}
	png, err := rasterizer.Rasterize(ctx, svg, RasterizeOptions{
		Width:      width,
		Height:     height,
		Scale:      pngOptions.Scale,
		Background: pngOptions.Background,
	})
	if err != nil {
		return Result{}, fmt.Errorf("rtisvg: rasterize SVG: %w", err)
	}
	if len(png) > limits.MaxPNGBytes {
		return Result{}, fmt.Errorf("%w: generated PNG exceeds %d bytes", ErrLimitExceeded, limits.MaxPNGBytes)
	}
	result.PNG = png
	return result, nil
}

type defaultRasterizer struct{}

func (defaultRasterizer) Rasterize(ctx context.Context, document []byte, options RasterizeOptions) ([]byte, error) {
	png, err := svgpng.Rasterize(ctx, document, svgpng.Options{
		Width:      options.Width,
		Height:     options.Height,
		Scale:      options.Scale,
		Background: options.Background,
	})
	if errors.Is(err, svgpng.ErrUnavailable) {
		return nil, ErrRasterUnavailable
	}
	return png, err
}
