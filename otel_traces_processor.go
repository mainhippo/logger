package logger

type OTelTracesProcessor int8

const (
	OTelTracesProcessorUnset OTelTracesProcessor = iota
	OTelTracesProcessorBatch
	OTelTracesProcessorSimple
)

func (p OTelTracesProcessor) String() string {
	switch p {
	case OTelTracesProcessorBatch:
		return "BATCH"
	case OTelTracesProcessorSimple:
		return "SIMPLE"
	default:
		return "UNSET"
	}
}

func (p OTelTracesProcessor) valid() bool {
	return p == OTelTracesProcessorBatch || p == OTelTracesProcessorSimple
}
