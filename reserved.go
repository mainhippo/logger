package logger

var recordBuiltinKeys = map[string]struct{}{
	"time":     {},
	"timeh":    {},
	"level":    {},
	"producer": {},
	"msg":      {},
	"trace_id": {},
	"span_id":  {},
}

func isRecordBuiltinKey(key string) bool {
	_, ok := recordBuiltinKeys[key]
	return ok
}

func isReservedKey(key string) bool {
	if key == "producer" {
		return false
	}
	return isRecordBuiltinKey(key)
}
