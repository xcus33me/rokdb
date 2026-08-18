package main

import (
	"fmt"

	db "github.com/xcus33me/rokdb/internal"
)

func main() {
	db, err := db.NewDB()
	if err != nil {
		panic(err)
	}

	if err = db.RecoverFromWal(); err != nil {
		panic(err)
	}

	// db.Set("123", []byte{123})
	//
	// db.Set("koko", []byte{242})
	fmt.Println(db.Get("123"))
	//
	fmt.Println(db.Get("koko"))

	// db.Set("petya", []byte{123})
	fmt.Println(db.Get("petya"))
}
