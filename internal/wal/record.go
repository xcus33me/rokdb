package wal

type Operation byte

const (
	SetOp Operation = iota + 1
	DeleteOp
)

type Record struct {
	Op    Operation
	Key   string
	Value []byte
}

func (op Operation) String() string {
	switch op {
	case SetOp:
		return "SET"
	case DeleteOp:
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}
