package wal

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

var _ WAL = (*TextWAL)(nil)

type TextWAL struct {
	file *os.File
}

func NewTextWAL(path string) (*TextWAL, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	return &TextWAL{
		file: file,
	}, nil
}

func (w *TextWAL) Write(record Record) error {
	var line string

	switch record.Op {
	case SetOp:
		line = fmt.Sprintf("%s %s %s\n", record.Op, record.Key, record.Value)
	case DeleteOp:
		line = fmt.Sprintf("%s %s\n", record.Op, record.Key)
	default:
		return fmt.Errorf("unknown operation: %s", record.Op)
	}

	if _, err := w.file.WriteString(line); err != nil {
		return err
	}

	return nil
}

func (w *TextWAL) Replay() ([]Record, error) {
	if _, err := w.file.Seek(0, 0); err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(w.file)
	records := make([]Record, 0)

	for scanner.Scan() {
		line := scanner.Text()
		slog.Debug("wal - got line", "record", line)

		rec, err := parseRecord(line)
		if err != nil {
			return nil, err
		}

		records = append(records, rec)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return records, nil
}

func (w *TextWAL) Close() error {
	return w.file.Close()
}

func parseRecord(r string) (Record, error) {
	parts := strings.SplitN(r, " ", 3)

	if len(parts) < 2 {
		return Record{}, fmt.Errorf("invalid WAL record: %q", r)
	}

	op, err := parseOperation(parts[0])
	if err != nil {
		return Record{}, err
	}

	switch op {
	case SetOp:
		if len(parts) != 3 {
			return Record{}, fmt.Errorf("invalid SET record: %q", r)
		}

		return Record{
			Op:    op,
			Key:   parts[1],
			Value: []byte(parts[2]),
		}, nil

	case DeleteOp:
		return Record{
			Op:  op,
			Key: parts[1],
		}, nil
	}

	return Record{}, fmt.Errorf("unexpected operation")
}

func parseOperation(s string) (Operation, error) {
	switch s {
	case "SET":
		return SetOp, nil
	case "DELETE":
		return DeleteOp, nil
	default:
		return 0, fmt.Errorf("unknown operation: %q", s)
	}
}
