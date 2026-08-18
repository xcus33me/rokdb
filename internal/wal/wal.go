package wal

type WAL interface {
	Write(record Record) error
	Replay() ([]Record, error)
	Close() error
}
