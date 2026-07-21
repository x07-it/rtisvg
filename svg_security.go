package rtisvg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

var blockedSVGElements = map[string]struct{}{
	"script":           {},
	"foreignobject":    {},
	"iframe":           {},
	"object":           {},
	"embed":            {},
	"audio":            {},
	"video":            {},
	"style":            {},
	"link":             {},
	"meta":             {},
	"animate":          {},
	"animatemotion":    {},
	"animatetransform": {},
	"set":              {},
}

func validateSVG(document []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(document))
	rootSeen := false

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("%w: malformed XML: %v", ErrUnsafeSVG, err)
		}

		switch value := token.(type) {
		case xml.Directive:
			return fmt.Errorf("%w: XML directives and doctypes are not allowed", ErrUnsafeSVG)
		case xml.StartElement:
			name := strings.ToLower(value.Name.Local)
			if !rootSeen {
				if name != "svg" {
					return fmt.Errorf("%w: root element must be <svg>", ErrUnsafeSVG)
				}
				rootSeen = true
			}
			if _, blocked := blockedSVGElements[name]; blocked {
				return fmt.Errorf("%w: <%s> is not allowed", ErrUnsafeSVG, value.Name.Local)
			}
			for _, attr := range value.Attr {
				attrName := strings.ToLower(attr.Name.Local)
				attrValue := strings.TrimSpace(attr.Value)
				if hasExternalURL(attrValue) {
					return fmt.Errorf("%w: external URL in attribute %q is not allowed", ErrUnsafeSVG, attr.Name.Local)
				}
				if strings.HasPrefix(attrName, "on") {
					return fmt.Errorf("%w: event attribute %q is not allowed", ErrUnsafeSVG, attr.Name.Local)
				}
				switch attrName {
				case "href", "src":
					if attrValue != "" && !strings.HasPrefix(attrValue, "#") {
						return fmt.Errorf("%w: external reference in %q is not allowed", ErrUnsafeSVG, attr.Name.Local)
					}
				case "style":
					if strings.Contains(strings.ToLower(attrValue), "@import") || hasExternalURL(attrValue) {
						return fmt.Errorf("%w: external CSS reference is not allowed", ErrUnsafeSVG)
					}
				}
			}
		}
	}
	if !rootSeen {
		return fmt.Errorf("%w: no <svg> root element", ErrUnsafeSVG)
	}
	return nil
}

func hasExternalURL(value string) bool {
	lower := asciiLower(value)
	for {
		start := strings.Index(lower, "url(")
		if start < 0 {
			return false
		}
		rest := value[start+4:]
		end := strings.IndexByte(rest, ')')
		if end < 0 {
			return true
		}
		target := strings.TrimSpace(rest[:end])
		target = strings.Trim(target, "\"'")
		if target != "" && !strings.HasPrefix(target, "#") {
			return true
		}
		value = rest[end+1:]
		lower = asciiLower(value)
	}
}

func asciiLower(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for i := 0; i < len(value); i++ {
		b := value[i]
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		out.WriteByte(b)
	}
	return out.String()
}
