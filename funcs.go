package rtisvg

import (
	"fmt"
	"html/template"
	"math"
	"strings"
)

func templateFuncs() template.FuncMap {
	return template.FuncMap{
		"add": func(a, b float64) float64 { return a + b },
		"sub": func(a, b float64) float64 { return a - b },
		"mul": func(a, b float64) float64 { return a * b },
		"div": safeDiv,
		"mod": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a % b
		},
		"even":    func(v int) bool { return v%2 == 0 },
		"odd":     func(v int) bool { return v%2 != 0 },
		"lower":   strings.ToLower,
		"upper":   strings.ToUpper,
		"trim":    strings.TrimSpace,
		"default": defaultValue,
	}
}

func safeDiv(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("rtisvg: template division by zero")
	}
	return a / b, nil
}

func defaultValue(fallback, value any) any {
	if value == nil {
		return fallback
	}
	switch v := value.(type) {
	case string:
		if v == "" {
			return fallback
		}
	case float64:
		if v == 0 || math.IsNaN(v) {
			return fallback
		}
	}
	return value
}
