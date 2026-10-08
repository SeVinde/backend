package admin

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// secretPrefixLen is how many characters of a secret hash are shown.
const secretPrefixLen = 8

// rowMap converts a model (pointer or value) into a raw JSON row containing
// every schema column (relations are not included).
func (t *Table) rowMap(model any) map[string]any {
	v := reflect.Indirect(reflect.ValueOf(model))
	row := make(map[string]any, len(t.Columns)+4)
	for _, c := range t.Columns {
		if c.index == nil {
			continue // virtual (password)
		}
		row[c.Name] = outValue(c, v.FieldByIndex(c.index))
	}
	return row
}

func outValue(c *Column, f reflect.Value) any {
	switch x := f.Interface().(type) {
	case gorm.DeletedAt:
		if !x.Valid {
			return nil
		}
		return serialize.Time(x.Time)
	case time.Time:
		if x.IsZero() {
			return nil
		}
		return serialize.Time(x)
	case *time.Time:
		return serialize.TimePtr(x)
	}
	if f.Kind() == reflect.Pointer {
		if f.IsNil() {
			return nil
		}
		f = f.Elem()
	}
	if c.prefixOnly {
		s := f.String()
		if len(s) > secretPrefixLen {
			s = s[:secretPrefixLen] + "…"
		}
		return s
	}
	return f.Interface()
}

// modelID returns the ID field of a model pointer.
func modelID(model any) uint {
	v := reflect.Indirect(reflect.ValueOf(model)).FieldByName("ID")
	if !v.IsValid() {
		return 0
	}
	return uint(v.Uint())
}

// sliceModels returns the elements (as pointers) of a pointer to a slice.
func sliceModels(slicePtr any) []any {
	v := reflect.Indirect(reflect.ValueOf(slicePtr))
	out := make([]any, v.Len())
	for i := 0; i < v.Len(); i++ {
		out[i] = v.Index(i).Addr().Interface()
	}
	return out
}

// coerce converts a JSON value into the Go value stored for column c.
// It returns a Romanian error message on failure.
func coerce(c *Column, raw any) (any, string) {
	if raw == nil {
		if c.Nullable {
			return nil, ""
		}
		return nil, "Câmpul nu poate fi gol"
	}
	switch c.Type {
	case TypeString, TypeText, TypeEnum:
		s, ok := raw.(string)
		if !ok {
			if n, isNum := raw.(float64); isNum && c.Type != TypeEnum {
				s = strconv.FormatFloat(n, 'f', -1, 64)
			} else {
				return nil, "Trebuie să fie text"
			}
		}
		if c.Type == TypeEnum {
			if s == "" && c.Nullable {
				return nil, ""
			}
			if !models.In(s, c.Enum) {
				return nil, fmt.Sprintf("Valoare invalidă (permis: %s)", strings.Join(c.Enum, ", "))
			}
		}
		return s, ""
	case TypeJSON:
		switch x := raw.(type) {
		case string:
			if strings.TrimSpace(x) != "" && !json.Valid([]byte(x)) {
				return nil, "JSON invalid"
			}
			return x, ""
		default:
			b, err := json.Marshal(x)
			if err != nil {
				return nil, "JSON invalid"
			}
			return string(b), ""
		}
	case TypeInt:
		var n float64
		switch x := raw.(type) {
		case float64:
			n = x
		case string:
			x = strings.TrimSpace(x)
			if x == "" && c.Nullable {
				return nil, ""
			}
			f, err := strconv.ParseFloat(x, 64)
			if err != nil {
				return nil, "Trebuie să fie un număr întreg"
			}
			n = f
		default:
			return nil, "Trebuie să fie un număr întreg"
		}
		if n != math.Trunc(n) {
			return nil, "Trebuie să fie un număr întreg"
		}
		if msg := checkBounds(c, n); msg != "" {
			return nil, msg
		}
		if c.Relation != nil || strings.HasSuffix(c.Name, "_id") {
			if n < 0 {
				return nil, "Valoare invalidă"
			}
			if n == 0 {
				if c.Nullable {
					return nil, ""
				}
				return nil, "Câmp obligatoriu"
			}
		}
		return int64(n), ""
	case TypeFloat:
		var n float64
		switch x := raw.(type) {
		case float64:
			n = x
		case string:
			x = strings.TrimSpace(x)
			if x == "" && c.Nullable {
				return nil, ""
			}
			f, err := strconv.ParseFloat(strings.ReplaceAll(x, ",", "."), 64)
			if err != nil {
				return nil, "Trebuie să fie un număr"
			}
			n = f
		default:
			return nil, "Trebuie să fie un număr"
		}
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, "Trebuie să fie un număr"
		}
		if msg := checkBounds(c, n); msg != "" {
			return nil, msg
		}
		return n, ""
	case TypeBool:
		switch x := raw.(type) {
		case bool:
			return x, ""
		case float64:
			return x != 0, ""
		case string:
			if b, ok := parseBool(x); ok {
				return b, ""
			}
		}
		return nil, "Trebuie să fie adevărat sau fals"
	case TypeDatetime:
		s, ok := raw.(string)
		if !ok {
			return nil, "Dată invalidă"
		}
		if strings.TrimSpace(s) == "" {
			if c.Nullable {
				return nil, ""
			}
			return nil, "Câmpul nu poate fi gol"
		}
		tm, ok := parseTime(s)
		if !ok {
			return nil, "Dată invalidă (format ISO-8601)"
		}
		return tm, ""
	}
	return nil, "Tip necunoscut"
}

func checkBounds(c *Column, n float64) string {
	if c.Min != nil && n < *c.Min {
		return fmt.Sprintf("Valoarea minimă este %s", strconv.FormatFloat(*c.Min, 'f', -1, 64))
	}
	if c.Max != nil && n > *c.Max {
		return fmt.Sprintf("Valoarea maximă este %s", strconv.FormatFloat(*c.Max, 'f', -1, 64))
	}
	return ""
}

func parseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "da", "on":
		return true, true
	case "0", "false", "no", "nu", "off":
		return false, true
	}
	return false, false
}

var timeLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02"}

// parseTime accepts ISO-8601 timestamps and plain dates (UTC).
func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, l := range timeLayouts {
		if tm, err := time.Parse(l, s); err == nil {
			return tm.UTC(), true
		}
	}
	return time.Time{}, false
}

// filterValue converts a query string value for an equality filter.
// isNull=true means "IS NULL".
func filterValue(c *Column, s string) (val any, isNull bool, ok bool) {
	if strings.EqualFold(s, "null") && c.Nullable {
		return nil, true, true
	}
	switch c.Type {
	case TypeInt:
		n, err := strconv.ParseInt(s, 10, 64)
		return n, false, err == nil
	case TypeFloat:
		f, err := strconv.ParseFloat(s, 64)
		return f, false, err == nil
	case TypeBool:
		b, okb := parseBool(s)
		return b, false, okb
	case TypeEnum:
		return s, false, models.In(s, c.Enum)
	default:
		return s, false, true
	}
}
