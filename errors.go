package rtisvg

import "errors"

var (
	ErrNilDatabase       = errors.New("rtisvg: nil database")
	ErrEmptyQuery        = errors.New("rtisvg: empty SQL query")
	ErrInvalidTemplate   = errors.New("rtisvg: invalid template")
	ErrInvalidColumns    = errors.New("rtisvg: invalid columns")
	ErrInvalidLayout     = errors.New("rtisvg: invalid layout")
	ErrUnsafeSVG         = errors.New("rtisvg: unsafe SVG")
	ErrLimitExceeded     = errors.New("rtisvg: limit exceeded")
	ErrNilRasterizer     = errors.New("rtisvg: nil rasterizer")
	ErrRasterUnavailable = errors.New("rtisvg: PNG rasterizer unavailable in this build")
)
