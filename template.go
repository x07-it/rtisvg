package rtisvg

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// FileTemplate creates a Template for one file on the local filesystem.
func FileTemplate(path string) Template {
	clean := filepath.Clean(path)
	dir, name := filepath.Split(clean)
	if dir == "" {
		dir = "."
	}
	return Template{FS: os.DirFS(dir), Path: name}
}

func readTemplate(source Template, maxBytes int64) ([]byte, error) {
	if source.FS == nil || strings.TrimSpace(source.Path) == "" {
		return nil, fmt.Errorf("%w: FS and Path are required", ErrInvalidTemplate)
	}

	f, err := source.FS.Open(source.Path)
	if err != nil {
		return nil, fmt.Errorf("%w: open %q: %v", ErrInvalidTemplate, source.Path, err)
	}
	defer f.Close()

	var out bytes.Buffer
	n, err := io.Copy(&out, io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read %q: %v", ErrInvalidTemplate, source.Path, err)
	}
	if n > maxBytes {
		return nil, fmt.Errorf("%w: SVG template exceeds %d bytes", ErrLimitExceeded, maxBytes)
	}
	if out.Len() == 0 {
		return nil, fmt.Errorf("%w: empty SVG template", ErrInvalidTemplate)
	}
	return out.Bytes(), nil
}
