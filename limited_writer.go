package rtisvg

import (
	"bytes"
	"fmt"
)

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.buf.Len()+len(p) > w.max {
		return 0, fmt.Errorf("%w: generated SVG exceeds %d bytes", ErrLimitExceeded, w.max)
	}
	return w.buf.Write(p)
}

func (w *limitedBuffer) Bytes() []byte { return w.buf.Bytes() }
