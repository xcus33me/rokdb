package db

import (
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/xcus33me/rokdb/internal/wal"
)

type DB struct {
	mu     sync.RWMutex
	data   map[string][]byte
	wal    wal.WAL
	logger *slog.Logger
}

func NewDB() (*DB, error) {
	wal, err := wal.NewTextWAL("log.txt")
	if err != nil {
		return nil, err
	}

	logger := slog.New(
		slog.NewTextHandler(os.Stdout, nil),
	)

	return &DB{
		data:   make(map[string][]byte),
		wal:    wal,
		logger: logger,
	}, nil
}

func (db *DB) Set(key string, value []byte) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	record := wal.Record{
		Op:    wal.SetOp,
		Key:   key,
		Value: value,
	}

	if err := db.wal.Write(record); err != nil {
		db.logger.Error("db - Set - failed to write WAL", "key", key, "error", err)
		return false
	}

	db.data[key] = value

	return true
}

func (db *DB) Get(key string) ([]byte, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	value, ok := db.data[key]
	return value, ok
}

func (db *DB) Delete(key string) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	record := wal.Record{
		Op:    wal.DeleteOp,
		Key:   key,
		Value: nil,
	}

	if err := db.wal.Write(record); err != nil {
		db.logger.Error("db - Delete - failed to write WAL", "key", key, "error", err)
		return false
	}

	delete(db.data, key)

	return true
}

func (db *DB) RecoverFromWal() error {
	records, err := db.wal.Replay()
	if err != nil {
		slog.Error("db - recoverFromWal", "error", err)
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	for _, rec := range records {
		switch rec.Op {
		case wal.SetOp:
			db.data[rec.Key] = rec.Value
		case wal.DeleteOp:
			delete(db.data, rec.Key)
		default:
			return fmt.Errorf("unknown operator: %s", rec.Op)
		}
	}

	return nil
}
