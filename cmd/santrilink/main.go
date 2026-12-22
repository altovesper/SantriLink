// Command santrilink serves the pengurus web app, the wali and gate PWAs and
// the landing page.
package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/altovesper/santrilink/internal/keys"
	"github.com/altovesper/santrilink/internal/seed"
	"github.com/altovesper/santrilink/internal/store"
	"github.com/altovesper/santrilink/internal/web"
)

func main() {
	addr := flag.String("addr", env("SANTRILINK_ADDR", "localhost:8790"), "listen address")
	dbURL := flag.String("db", env("SANTRILINK_DB", "postgres://santrilink_app@localhost:54329/santrilink"), "app role connection URL")
	live := flag.Bool("live-clock", false, "use the real clock instead of the locked demo time")
	flag.Parse()

	ctx := context.Background()
	st, err := store.Open(ctx, *dbURL)
	if err != nil {
		log.Fatal(err)
	}
	if !*live {
		st.Now = seed.Now
	}
	key, err := keys.Load()
	if err != nil {
		log.Fatal(err)
	}
	srv, err := web.New(ctx, st, key, seed.Slug)
	if err != nil {
		log.Fatal(err)
	}
	slog.Info("santrilink", "addr", "http://"+*addr)
	hs := &http.Server{Addr: *addr, Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(hs.ListenAndServe())
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
