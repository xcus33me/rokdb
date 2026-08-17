package main

import (
	"fmt"
	"sync"
)

type DB struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func newDB() *DB {
	return &DB{
		data: make(map[string][]byte),
	}
}

func (db *DB) Set(key string, value []byte) {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.data[key] = value
}

func (db *DB) Get(key string) ([]byte, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	value, ok := db.data[key]
	return value, ok
}

func main() {
	db := newDB()

	db.Set("123", []byte{123})
	fmt.Println(db.Get("123"))
}
