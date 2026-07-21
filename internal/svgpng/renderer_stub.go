//go:build rtisvg_noraster

package svgpng

import "context"

type Options struct {
	Width      int
	Height     int
	Scale      float64
	Background string
}

func Rasterize(context.Context, []byte, Options) ([]byte, error) {
	return nil, ErrUnavailable
}
