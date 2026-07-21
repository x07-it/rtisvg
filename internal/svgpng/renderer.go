//go:build !rtisvg_noraster

package svgpng

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/fyne-io/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Options struct {
	Width      int
	Height     int
	Scale      float64
	Background string
}

func Rasterize(ctx context.Context, document []byte, options Options) ([]byte, error) {
	if options.Width <= 0 || options.Height <= 0 {
		return nil, fmt.Errorf("invalid SVG dimensions %dx%d", options.Width, options.Height)
	}
	if options.Scale <= 0 || math.IsNaN(options.Scale) || math.IsInf(options.Scale, 0) {
		options.Scale = 1
	}
	pixelWidth := int(math.Ceil(float64(options.Width) * options.Scale))
	pixelHeight := int(math.Ceil(float64(options.Height) * options.Scale))
	if pixelWidth <= 0 || pixelHeight <= 0 {
		return nil, fmt.Errorf("invalid PNG dimensions %dx%d", pixelWidth, pixelHeight)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	canvas := image.NewRGBA(image.Rect(0, 0, pixelWidth, pixelHeight))
	if strings.TrimSpace(options.Background) != "" {
		background, err := parseColor(options.Background)
		if err != nil {
			return nil, fmt.Errorf("parse PNG background: %w", err)
		}
		draw.Draw(canvas, canvas.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	}

	icon, err := oksvg.ReadIconStream(bytes.NewReader(document))
	if err != nil {
		return nil, fmt.Errorf("parse SVG paths: %w", err)
	}
	icon.SetTarget(0, 0, float64(pixelWidth), float64(pixelHeight))
	scanner := rasterx.NewScannerGV(pixelWidth, pixelHeight, canvas, canvas.Bounds())
	dasher := rasterx.NewDasher(pixelWidth, pixelHeight, scanner)
	icon.Draw(dasher, 1)

	if err := drawSVGText(ctx, canvas, document, options.Scale); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var output bytes.Buffer
	if err := png.Encode(&output, canvas); err != nil {
		return nil, fmt.Errorf("encode PNG: %w", err)
	}
	return output.Bytes(), nil
}

type affine struct {
	a, b, c, d, e, f float64
	unsupported      bool
}

func identity() affine { return affine{a: 1, d: 1} }

func (m affine) multiply(n affine) affine {
	return affine{
		a:           m.a*n.a + m.c*n.b,
		b:           m.b*n.a + m.d*n.b,
		c:           m.a*n.c + m.c*n.d,
		d:           m.b*n.c + m.d*n.d,
		e:           m.a*n.e + m.c*n.f + m.e,
		f:           m.b*n.e + m.d*n.f + m.f,
		unsupported: m.unsupported || n.unsupported,
	}
}

func (m affine) point(x, y float64) (float64, float64) {
	return m.a*x + m.c*y + m.e, m.b*x + m.d*y + m.f
}

type textStyle struct {
	fill        string
	opacity     float64
	fillOpacity float64
	fontSize    float64
	bold        bool
	italic      bool
	anchor      string
	x           float64
	y           float64
	hasX        bool
	hasY        bool
	inText      bool
	transform   affine
}

func defaultTextStyle() textStyle {
	return textStyle{
		fill:        "#000000",
		opacity:     1,
		fillOpacity: 1,
		fontSize:    16,
		anchor:      "start",
		transform:   identity(),
	}
}

func drawSVGText(ctx context.Context, dst *image.RGBA, document []byte, scale float64) error {
	decoder := xml.NewDecoder(bytes.NewReader(document))
	stack := []textStyle{defaultTextStyle()}
	faces := newFaceCache()
	defer faces.close()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		token, err := decoder.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("parse SVG text: %w", err)
		}

		switch value := token.(type) {
		case xml.StartElement:
			state := stack[len(stack)-1]
			state = applyTextAttributes(state, value.Attr)
			name := strings.ToLower(value.Name.Local)
			if name == "text" || name == "tspan" {
				state.inText = true
			}
			stack = append(stack, state)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			state := &stack[len(stack)-1]
			if !state.inText {
				continue
			}
			text := collapseSVGWhitespace(string(value))
			if text == "" {
				continue
			}
			advance, err := drawTextRun(dst, text, *state, scale, faces)
			if err != nil {
				return err
			}
			state.x += advance
			state.hasX = true
		}
	}
}

func applyTextAttributes(state textStyle, attrs []xml.Attr) textStyle {
	presentation := make(map[string]string, len(attrs)+8)
	for _, attr := range attrs {
		name := strings.ToLower(attr.Name.Local)
		if name == "style" {
			continue
		}
		presentation[name] = strings.TrimSpace(attr.Value)
	}
	for _, attr := range attrs {
		if strings.EqualFold(attr.Name.Local, "style") {
			for key, value := range parseStyle(attr.Value) {
				presentation[key] = value
			}
		}
	}

	if value, ok := presentation["fill"]; ok && value != "" {
		state.fill = value
	}
	if value, ok := presentation["opacity"]; ok {
		state.opacity *= parseUnitInterval(value, 1)
	}
	if value, ok := presentation["fill-opacity"]; ok {
		state.fillOpacity *= parseUnitInterval(value, 1)
	}
	if value, ok := presentation["font-size"]; ok {
		if parsed, err := parseLength(value); err == nil && parsed > 0 {
			state.fontSize = parsed
		}
	}
	if value, ok := presentation["font-weight"]; ok {
		state.bold = strings.EqualFold(value, "bold") || strings.EqualFold(value, "bolder") || numericWeight(value) >= 600
	}
	if value, ok := presentation["font-style"]; ok {
		state.italic = strings.EqualFold(value, "italic") || strings.EqualFold(value, "oblique")
	}
	if value, ok := presentation["text-anchor"]; ok {
		switch strings.ToLower(value) {
		case "middle", "end", "start":
			state.anchor = strings.ToLower(value)
		}
	}
	if value, ok := presentation["x"]; ok {
		if parsed, err := parseLength(firstCoordinate(value)); err == nil {
			state.x, state.hasX = parsed, true
		}
	}
	if value, ok := presentation["y"]; ok {
		if parsed, err := parseLength(firstCoordinate(value)); err == nil {
			state.y, state.hasY = parsed, true
		}
	}
	if value, ok := presentation["dx"]; ok {
		if parsed, err := parseLength(firstCoordinate(value)); err == nil {
			state.x += parsed
		}
	}
	if value, ok := presentation["dy"]; ok {
		if parsed, err := parseLength(firstCoordinate(value)); err == nil {
			state.y += parsed
		}
	}
	if value, ok := presentation["transform"]; ok && value != "" {
		state.transform = state.transform.multiply(parseTransform(value))
	}
	return state
}

func drawTextRun(dst *image.RGBA, text string, state textStyle, scale float64, faces *faceCache) (float64, error) {
	if state.transform.unsupported || math.Abs(state.transform.b) > 1e-9 || math.Abs(state.transform.c) > 1e-9 {
		return 0, fmt.Errorf("render SVG text: rotated or skewed text transforms are not supported")
	}
	if state.transform.a <= 0 || state.transform.d <= 0 || math.Abs(state.transform.a-state.transform.d) > 1e-9 {
		return 0, fmt.Errorf("render SVG text: mirrored or non-uniform scale transforms are not supported")
	}
	if !state.hasX || !state.hasY {
		return 0, fmt.Errorf("render SVG text: <text> and <tspan> require numeric x and y coordinates")
	}

	fill, err := parseColor(state.fill)
	if err != nil {
		return 0, fmt.Errorf("render SVG text fill %q: %w", state.fill, err)
	}
	alpha := float64(fill.A) * state.opacity * state.fillOpacity
	if alpha <= 0 {
		return 0, nil
	}
	if alpha > 255 {
		alpha = 255
	}
	fill.A = uint8(math.Round(alpha))

	x, y := state.transform.point(state.x, state.y)
	transformScale := (math.Abs(state.transform.a) + math.Abs(state.transform.d)) / 2
	if transformScale == 0 {
		return 0, nil
	}
	face, err := faces.get(state.fontSize*transformScale*scale, state.bold, state.italic)
	if err != nil {
		return 0, fmt.Errorf("create SVG font face: %w", err)
	}

	drawer := font.Drawer{Dst: dst, Src: image.NewUniform(fill), Face: face}
	advance := drawer.MeasureString(text)
	advancePx := float64(advance) / 64
	x *= scale
	y *= scale
	switch state.anchor {
	case "middle":
		x -= advancePx / 2
	case "end":
		x -= advancePx
	}
	drawer.Dot = fixed.Point26_6{X: fixed.Int26_6(math.Round(x * 64)), Y: fixed.Int26_6(math.Round(y * 64))}
	drawer.DrawString(text)
	return advancePx / (scale * state.transform.a), nil
}

type faceKey struct {
	size   int64
	bold   bool
	italic bool
}

type faceCache struct {
	faces map[faceKey]font.Face
}

var (
	fontsOnce sync.Once
	fontsData struct {
		regular, bold, italic, boldItalic *opentype.Font
		err                               error
	}
)

func newFaceCache() *faceCache { return &faceCache{faces: make(map[faceKey]font.Face)} }

func (c *faceCache) get(size float64, bold, italic bool) (font.Face, error) {
	fontsOnce.Do(func() {
		fontsData.regular, fontsData.err = opentype.Parse(goregular.TTF)
		if fontsData.err != nil {
			return
		}
		fontsData.bold, fontsData.err = opentype.Parse(gobold.TTF)
		if fontsData.err != nil {
			return
		}
		fontsData.italic, fontsData.err = opentype.Parse(goitalic.TTF)
		if fontsData.err != nil {
			return
		}
		fontsData.boldItalic, fontsData.err = opentype.Parse(gobolditalic.TTF)
	})
	if fontsData.err != nil {
		return nil, fontsData.err
	}
	if size < 1 {
		size = 1
	}
	key := faceKey{size: int64(math.Round(size * 100)), bold: bold, italic: italic}
	if face, ok := c.faces[key]; ok {
		return face, nil
	}
	selected := fontsData.regular
	switch {
	case bold && italic:
		selected = fontsData.boldItalic
	case bold:
		selected = fontsData.bold
	case italic:
		selected = fontsData.italic
	}
	face, err := opentype.NewFace(selected, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	c.faces[key] = face
	return face, nil
}

func (c *faceCache) close() {
	for _, face := range c.faces {
		if closer, ok := face.(io.Closer); ok {
			_ = closer.Close()
		}
	}
}

func parseStyle(value string) map[string]string {
	out := make(map[string]string)
	for _, declaration := range strings.Split(value, ";") {
		key, val, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if key != "" {
			out[key] = strings.TrimSpace(val)
		}
	}
	return out
}

func parseTransform(value string) affine {
	result := identity()
	remaining := strings.TrimSpace(value)
	for remaining != "" {
		open := strings.IndexByte(remaining, '(')
		close := strings.IndexByte(remaining, ')')
		if open <= 0 || close < open {
			result.unsupported = true
			return result
		}
		name := strings.ToLower(strings.TrimSpace(remaining[:open]))
		values, ok := parseNumbers(remaining[open+1 : close])
		if !ok {
			result.unsupported = true
			return result
		}
		local := identity()
		switch name {
		case "translate":
			if len(values) < 1 || len(values) > 2 {
				local.unsupported = true
			} else {
				local.e = values[0]
				if len(values) == 2 {
					local.f = values[1]
				}
			}
		case "scale":
			if len(values) < 1 || len(values) > 2 {
				local.unsupported = true
			} else {
				local.a, local.d = values[0], values[0]
				if len(values) == 2 {
					local.d = values[1]
				}
			}
		case "matrix":
			if len(values) != 6 {
				local.unsupported = true
			} else {
				local = affine{a: values[0], b: values[1], c: values[2], d: values[3], e: values[4], f: values[5]}
				if math.Abs(local.b) > 1e-9 || math.Abs(local.c) > 1e-9 {
					local.unsupported = true
				}
			}
		default:
			local.unsupported = true
		}
		result = result.multiply(local)
		remaining = strings.TrimSpace(remaining[close+1:])
	}
	return result
}

func parseNumbers(value string) ([]float64, bool) {
	fields := strings.FieldsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r == ',' })
	out := make([]float64, len(fields))
	for i, field := range fields {
		parsed, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return nil, false
		}
		out[i] = parsed
	}
	return out, true
}

func parseLength(value string) (float64, error) {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(value, "px")
	if value == "" || strings.ContainsAny(value, "%emrptcivw") {
		return 0, fmt.Errorf("unsupported length %q", value)
	}
	return strconv.ParseFloat(value, 64)
}

func firstCoordinate(value string) string {
	fields := strings.FieldsFunc(value, func(r rune) bool { return unicode.IsSpace(r) || r == ',' })
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func numericWeight(value string) int {
	parsed, _ := strconv.Atoi(strings.TrimSpace(value))
	return parsed
}

func parseUnitInterval(value string, fallback float64) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return fallback
	}
	return math.Max(0, math.Min(1, parsed))
}

func collapseSVGWhitespace(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return strings.Join(strings.Fields(value), " ")
}

func parseColor(value string) (color.NRGBA, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "", "currentcolor", "black":
		return color.NRGBA{A: 255}, nil
	case "none", "transparent":
		return color.NRGBA{}, nil
	case "white":
		return color.NRGBA{R: 255, G: 255, B: 255, A: 255}, nil
	case "red":
		return color.NRGBA{R: 255, A: 255}, nil
	case "green":
		return color.NRGBA{G: 128, A: 255}, nil
	case "blue":
		return color.NRGBA{B: 255, A: 255}, nil
	case "gray", "grey":
		return color.NRGBA{R: 128, G: 128, B: 128, A: 255}, nil
	}
	if strings.HasPrefix(value, "#") {
		return parseHexColor(strings.TrimPrefix(value, "#"))
	}
	if strings.HasPrefix(value, "rgb(") && strings.HasSuffix(value, ")") {
		return parseRGBFunction(value[4:len(value)-1], false)
	}
	if strings.HasPrefix(value, "rgba(") && strings.HasSuffix(value, ")") {
		return parseRGBFunction(value[5:len(value)-1], true)
	}
	parsed, err := oksvg.ParseSVGColor(value)
	if err == nil {
		r, g, b, a := parsed.RGBA()
		return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}, nil
	}
	return color.NRGBA{}, fmt.Errorf("unsupported color %q", value)
}

func parseHexColor(value string) (color.NRGBA, error) {
	expand := func(b byte) byte { return (b << 4) | b }
	hex := func(part string) (uint8, error) {
		parsed, err := strconv.ParseUint(part, 16, 8)
		return uint8(parsed), err
	}
	switch len(value) {
	case 3, 4:
		parts := make([]byte, len(value))
		for i := range value {
			parsed, err := strconv.ParseUint(value[i:i+1], 16, 4)
			if err != nil {
				return color.NRGBA{}, err
			}
			parts[i] = expand(byte(parsed))
		}
		out := color.NRGBA{R: parts[0], G: parts[1], B: parts[2], A: 255}
		if len(parts) == 4 {
			out.A = parts[3]
		}
		return out, nil
	case 6, 8:
		r, err := hex(value[0:2])
		if err != nil {
			return color.NRGBA{}, err
		}
		g, err := hex(value[2:4])
		if err != nil {
			return color.NRGBA{}, err
		}
		b, err := hex(value[4:6])
		if err != nil {
			return color.NRGBA{}, err
		}
		a := uint8(255)
		if len(value) == 8 {
			a, err = hex(value[6:8])
			if err != nil {
				return color.NRGBA{}, err
			}
		}
		return color.NRGBA{R: r, G: g, B: b, A: a}, nil
	default:
		return color.NRGBA{}, fmt.Errorf("invalid hexadecimal color")
	}
}

func parseRGBFunction(value string, alpha bool) (color.NRGBA, error) {
	parts := strings.Split(value, ",")
	expected := 3
	if alpha {
		expected = 4
	}
	if len(parts) != expected {
		return color.NRGBA{}, fmt.Errorf("invalid rgb color")
	}
	channels := [3]uint8{}
	for i := 0; i < 3; i++ {
		parsed, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err != nil || parsed < 0 || parsed > 255 {
			return color.NRGBA{}, fmt.Errorf("invalid rgb channel")
		}
		channels[i] = uint8(parsed)
	}
	out := color.NRGBA{R: channels[0], G: channels[1], B: channels[2], A: 255}
	if alpha {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
		if err != nil || parsed < 0 || parsed > 1 {
			return color.NRGBA{}, fmt.Errorf("invalid alpha channel")
		}
		out.A = uint8(math.Round(parsed * 255))
	}
	return out, nil
}
