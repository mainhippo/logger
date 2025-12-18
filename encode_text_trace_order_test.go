package logger

import "testing"

func TestEncodeText_OrderWithTraceSpanIDs(t *testing.T) {
	record := map[string]any{
		"timeh":    "2025-12-13T18:15:00.123+03:00",
		"time":     int64(1734131700123),
		"level":    "INFO",
		"producer": "p",
		"msg":      "hello",
		"trace_id": "trace",
		"span_id":  "span",
		"a":        "first",
		"b":        1,
	}

	got := string(encodeText(record))
	expected := "timeh=\"2025-12-13T18:15:00.123+03:00\" time=1734131700123 level=\"INFO\" producer=\"p\" msg=\"hello\" trace_id=\"trace\" span_id=\"span\" a=\"first\" b=1"
	if got != expected {
		t.Fatalf("unexpected text line:\nexpected: %s\n     got: %s", expected, got)
	}
}
