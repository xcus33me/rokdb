package main

import (
	"fmt"
	"os"
)

type Operation = string

const (
	SetOp    Operation = "SET"
	DeleteOp Operation = "DELETE"
)

type Record struct {
	Op    Operation
	Key   string
	Value []byte
}

type WAL struct {
	file *os.File
}

func newWal(path string) (*WAL, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	return &WAL{
		file: file,
	}, nil
}

func (w *WAL) Write(op Operation, key string, value []byte) error {
	var record string

	switch op {
	case SetOp:
		record = fmt.Sprintf("%s %s %s\n", op, key, value)
	case DeleteOp:
		record = fmt.Sprintf("%s %s", op, key)
	default:
		return fmt.Errorf("unknown operation: %s", op)
	}

	if _, err := w.file.WriteString(record); err != nil {
		return err
	}

	return nil
}

func (w *WAL) Replay() ([]Record, error) {
	// todo
}

func (w *WAL) Close() error {
	return w.file.Close()
}
