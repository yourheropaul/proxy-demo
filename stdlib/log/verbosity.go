package log

//go:generate go run github.com/dmarkham/enumer -type=Verbosity -json -text -yaml -transform=snake
type Verbosity int

const (
	Silent Verbosity = iota
	Error
	Info
	Warning
	Trace
)
