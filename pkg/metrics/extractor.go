package metrics

import (
	"encoding/json"
	"regexp"
	"strings"
)

var (
	matchFirstCap    = regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCap      = regexp.MustCompile("([a-z0-9])([A-Z])")
	matchInvalidChar = regexp.MustCompile("[^a-z0-9_]+")
	matchBinary      = regexp.MustCompile("^[01]+$")
)

// binaryKeys are fields that Tasmota (since 14.x) reports as a binary string,
// one digit per relay with relay 1 as the rightmost digit, e.g. "Power":"01".
var binaryKeys = map[string]bool{
	"status_power":      true,
	"status_power_lock": true,
}

// Extract parses a Tasmota JSON payload into a flat map. Nested objects are
// flattened into snake_case keys joined by "_". Values are:
//   - float64 for numbers, booleans and "ON"/"OFF" strings
//   - []float64 for arrays of such values (one entry per channel/relay)
//   - string for all other strings (used for labels and the info metric)
func Extract(message []byte) map[string]any {
	incoming := map[string]any{}
	if err := json.Unmarshal(message, &incoming); err != nil {
		return map[string]any{}
	}
	normalized := normalize(incoming)
	for k := range binaryKeys {
		if s, ok := normalized[k].(string); ok && matchBinary.MatchString(s) {
			values := make([]float64, len(s))
			for i := range s {
				// rightmost digit is relay 1
				if s[len(s)-1-i] == '1' {
					values[i] = 1
				}
			}
			normalized[k] = values
		}
	}
	return normalized
}

func normalize(incoming map[string]any) map[string]any {
	normalized := map[string]any{}
	for k, v := range incoming {
		key := toSnakeCase(k)
		if key == "" {
			continue
		}
		switch x := v.(type) {
		case map[string]any:
			for k1, v1 := range normalize(x) {
				normalized[key+"_"+k1] = v1
			}
		case []any:
			if values, ok := toFloats(x); ok {
				normalized[key] = values
			}
		default:
			if f, ok := toFloat(x); ok {
				normalized[key] = f
			} else if s, ok := x.(string); ok {
				normalized[key] = s
			}
		}
	}
	return normalized
}

// toFloat converts numbers, booleans and ON/OFF strings to a float64.
func toFloat(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case string:
		switch strings.ToUpper(x) {
		case "ON":
			return 1, true
		case "OFF":
			return 0, true
		}
	}
	return 0, false
}

// toFloats converts an array whose elements all convert with toFloat.
func toFloats(values []any) ([]float64, bool) {
	if len(values) == 0 {
		return nil, false
	}
	result := make([]float64, len(values))
	for i, v := range values {
		f, ok := toFloat(v)
		if !ok {
			return nil, false
		}
		result[i] = f
	}
	return result, true
}

// toSnakeCase converts a Tasmota JSON key to a valid Prometheus metric name part.
func toSnakeCase(camelCase string) string {
	snake := matchFirstCap.ReplaceAllString(camelCase, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	snake = strings.ToLower(snake)
	snake = matchInvalidChar.ReplaceAllString(snake, "_")
	return strings.Trim(snake, "_")
}
