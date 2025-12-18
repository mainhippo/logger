package logger

type Format int8

const (
	FormatUnset Format = iota
	FormatText
	FormatJSON
)

func (f Format) String() string {
	switch f {
	case FormatText:
		return "TEXT"
	case FormatJSON:
		return "JSON"
	default:
		return "UNSET"
	}
}

func (f Format) valid() bool {
	return f == FormatText || f == FormatJSON
}
