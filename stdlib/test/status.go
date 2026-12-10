package test

//go:generate enumer -type=Status -json -text -yaml -transform=snake
type Status int

const (
	Pending Status = iota
	Active
	Complete
	Failed
)
