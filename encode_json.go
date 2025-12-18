package logger

func sanitizeForJSON(v any) any {
	if v == nil {
		return nil
	}
	_, err := safeJSONMarshal(v)
	if err == nil {
		return v
	}
	return typeString(v)
}

func encodeJSON(record map[string]any) []byte {
	b, err := safeJSONMarshal(record)
	if err == nil {
		return b
	}

	safe := make(map[string]any, len(record)+1)
	safe["encode_error"] = err.Error()
	for k, v := range record {
		if k == "encode_error" {
			continue
		}
		safe[k] = sanitizeForJSON(v)
	}

	b2, err2 := safeJSONMarshal(safe)
	if err2 == nil {
		return b2
	}

	minimal := map[string]any{
		"producer":     sanitizeForJSON(record["producer"]),
		"time":         record["time"],
		"timeh":        record["timeh"],
		"level":        record["level"],
		"msg":          record["msg"],
		"encode_error": err2.Error(),
	}
	b3, err3 := safeJSONMarshal(minimal)
	if err3 == nil {
		return b3
	}

	fallback := map[string]any{"encode_error": err3.Error()}
	b4, err4 := safeJSONMarshal(fallback)
	if err4 != nil {
		return []byte(`{"encode_error":"logger: failed to encode json"}`)
	}
	return b4
}
