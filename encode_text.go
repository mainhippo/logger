package logger

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

func formatTextValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return "\"" + escapeTextString(x) + "\""
	case []byte:
		return "\"" + escapeTextString(string(x)) + "\""
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.FormatInt(int64(x), 10)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case uintptr:
		return strconv.FormatUint(uint64(x), 10)
	case float32:
		return strconv.FormatFloat(float64(x), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case json.Number:
		return x.String()
	default:
		b, err := safeJSONMarshal(v)
		if err == nil {
			return "\"" + escapeTextString(string(b)) + "\""
		}
		return "\"" + escapeTextString(typeString(v)) + "\""
	}
}

func encodeText(record map[string]any) []byte {
	orderedKeys := make([]string, 0, len(record))

	mandatory := []string{"timeh", "time", "level", "producer", "msg"}
	for _, k := range mandatory {
		if _, ok := record[k]; ok {
			orderedKeys = append(orderedKeys, k)
		}
	}

	if _, ok := record["trace_id"]; ok {
		orderedKeys = append(orderedKeys, "trace_id")
	}
	if _, ok := record["span_id"]; ok {
		orderedKeys = append(orderedKeys, "span_id")
	}

	extraKeys := make([]string, 0, len(record))
	for k := range record {
		if isRecordBuiltinKey(k) {
			continue
		}
		extraKeys = append(extraKeys, k)
	}
	sort.Strings(extraKeys)
	orderedKeys = append(orderedKeys, extraKeys...)

	var b strings.Builder
	for i, k := range orderedKeys {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(formatTextValue(record[k]))
	}
	return []byte(b.String())
}
