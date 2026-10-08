// Command seed populates the database idempotently (see package internal/seed).
package main

import (
	"log"

	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	gdb, err := db.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		log.Fatal(err)
	}
	if err := seed.Run(gdb, cfg); err != nil {
		log.Fatal(err)
	}
	log.Println("seed: done")
}
