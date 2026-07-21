package rtisvg

import (
	"fmt"
	"math"
)

const (
	defaultWidth        = 1200.0
	defaultPaddingX     = 40.0
	defaultTop          = 112.0
	defaultHeaderHeight = 56.0
	defaultRowHeight    = 52.0
	defaultBottom       = 40.0
	defaultCellPadding  = 14.0

	defaultMaxRows          = 10_000
	defaultMaxTemplateBytes = 4 << 20
	defaultMaxSVGBytes      = 16 << 20
	defaultMaxPNGBytes      = 64 << 20
	defaultMaxPixels        = int64(32_000_000)
)

func normalizeLayout(v Layout) Layout {
	if v.Width <= 0 {
		v.Width = defaultWidth
	}
	if v.PaddingX < 0 {
		v.PaddingX = 0
	} else if v.PaddingX == 0 {
		v.PaddingX = defaultPaddingX
	}
	if v.Top < 0 {
		v.Top = 0
	} else if v.Top == 0 {
		v.Top = defaultTop
	}
	if v.HeaderHeight <= 0 {
		v.HeaderHeight = defaultHeaderHeight
	}
	if v.RowHeight <= 0 {
		v.RowHeight = defaultRowHeight
	}
	if v.Bottom < 0 {
		v.Bottom = 0
	} else if v.Bottom == 0 {
		v.Bottom = defaultBottom
	}
	if v.CellPadding < 0 {
		v.CellPadding = 0
	} else if v.CellPadding == 0 {
		v.CellPadding = defaultCellPadding
	}
	return v
}

func normalizeLimits(v Limits) Limits {
	if v.MaxRows == 0 {
		v.MaxRows = defaultMaxRows
	}
	if v.MaxTemplateBytes <= 0 {
		v.MaxTemplateBytes = defaultMaxTemplateBytes
	}
	if v.MaxSVGBytes <= 0 {
		v.MaxSVGBytes = defaultMaxSVGBytes
	}
	if v.MaxPNGBytes <= 0 {
		v.MaxPNGBytes = defaultMaxPNGBytes
	}
	if v.MaxPixels <= 0 {
		v.MaxPixels = defaultMaxPixels
	}
	return v
}

func normalizePNG(v PNGOptions) PNGOptions {
	if v.Scale <= 0 || math.IsNaN(v.Scale) || math.IsInf(v.Scale, 0) {
		v.Scale = 1
	}
	return v
}

func validateLayout(v Layout) error {
	values := []struct {
		name  string
		value float64
		zero  bool
	}{
		{"Width", v.Width, false},
		{"PaddingX", v.PaddingX, true},
		{"Top", v.Top, true},
		{"HeaderHeight", v.HeaderHeight, false},
		{"RowHeight", v.RowHeight, false},
		{"Bottom", v.Bottom, true},
		{"CellPadding", v.CellPadding, true},
	}
	for _, item := range values {
		if math.IsNaN(item.value) || math.IsInf(item.value, 0) || item.value < 0 || (!item.zero && item.value == 0) {
			return fmt.Errorf("%w: %s=%v", ErrInvalidLayout, item.name, item.value)
		}
	}
	if v.Width <= 2*v.PaddingX {
		return fmt.Errorf("%w: Width must exceed twice PaddingX", ErrInvalidLayout)
	}
	return nil
}
