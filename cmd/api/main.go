package main

import (
	"context"
	"fmt"
	"log"
	"taskflow-api/internal/storage/sqlite"
)

func main() {
	ctx := context.Background()
	db, err := sqlite.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var name string
	err = db.QueryRowContext(ctx,
		"SELECT name FROM sqlite_master WHERE type='table' AND name='tasks'",
	).Scan(&name)
	if err != nil {
		log.Fatal("table not found: ", err)
	}
	fmt.Println("ok, table:", name)
}
