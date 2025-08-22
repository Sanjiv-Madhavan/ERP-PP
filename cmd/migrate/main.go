package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/sanjivmadhavan/ERP-PP/internal/db"
	"github.com/sanjivmadhavan/ERP-PP/internal/migrate"
)

func main() {
	var dsn string
	var direction string
	var steps int

	flag.StringVar(&dsn, "dsn", os.Getenv("POSTGRES_DSN"), "Postgres DSN (env POSTGRES_DSN)")
	flag.StringVar(&direction, "direction", "up", "up | down")
	flag.IntVar(&steps, "steps", 0, "steps for partial down (0 = all)")
	flag.Parse()

	if dsn == "" {
		log.Fatal("missing DSN: set -dsn or POSTGRES_DSN")
	}

	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer conn.Close()

	switch direction {
	case "up":
		if err := migrate.Up(conn); err != nil {
			log.Fatal(err)
		}
		fmt.Println("migrations: up OK")
	case "down":
		if err := migrate.Down(conn, steps); err != nil {
			log.Fatal(err)
		}
		fmt.Println("migrations: down OK")
	default:
		log.Fatalf("unknown direction: %s", direction)
	}
}
