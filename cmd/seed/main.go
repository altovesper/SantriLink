// Command seed migrates the database and loads the fixed demo data.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/altovesper/santrilink/internal/keys"
	"github.com/altovesper/santrilink/internal/seed"
	"github.com/altovesper/santrilink/internal/store"
)

func main() {
	owner := flag.String("db", env("SANTRILINK_DB_OWNER", "postgres://santrilink@localhost:54329/santrilink"), "owner connection URL")
	rooms := flag.Int("rooms", 12, "number of rooms (12 or 20)")
	flag.Parse()

	ctx := context.Background()
	if err := store.Migrate(ctx, *owner); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	priv, err := keys.Load()
	if err != nil {
		log.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, *owner)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)
	d := seed.Build(*rooms)
	if err := seed.Load(ctx, conn, d, priv); err != nil {
		log.Fatalf("seed: %v", err)
	}
	fmt.Printf("%s: %d kamar, %d santri, %d izin, %d malam piket tercatat\n",
		seed.Name, len(d.Rooms), len(d.Santri), len(d.Leaves), len(d.History))
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
