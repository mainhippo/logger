package logger

type OTelLogsProcessor int8

const (
	OTelLogsProcessorUnset OTelLogsProcessor = iota
	OTelLogsProcessorBatch
	OTelLogsProcessorSimple
)

func (p OTelLogsProcessor) String() string {
	switch p {
	case OTelLogsProcessorBatch:
		return "BATCH"
	case OTelLogsProcessorSimple:
		return "SIMPLE"
	default:
		return "UNSET"
	}
}

func (p OTelLogsProcessor) valid() bool {
	return p == OTelLogsProcessorBatch || p == OTelLogsProcessorSimple
}
